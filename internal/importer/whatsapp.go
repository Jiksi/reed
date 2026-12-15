package importer

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Jiksi/reed/internal/store"
)

const maxImportBytes = 50 << 20 // 50 MB

var (
	// Android: "15/12/26, 10.30 - Budi: Halo" or "12/15/2026, 10:30 AM - Budi: Halo"
	reAndroidLine = regexp.MustCompile(`^(\d{1,2}/\d{1,2}/\d{2,4}),\s+(\d{1,2}[:.]\d{2}(?:\s?[APap][Mm])?)\s+-\s+(.*)$`)
	// iOS: "[15/12/26, 10.30.45] Budi: Halo" or "[12/15/2026, 10:30:45 AM] Budi: Halo"
	reIOSLine    = regexp.MustCompile(`^\[(\d{1,2}/\d{1,2}/\d{2,4}),\s+(\d{1,2}[:.]\d{2}[:.]\d{2}(?:\s?[APap][Mm])?)\]\s+(.*)$`)
	reExtractURL = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)
)

// ImportResult summarizes a WhatsApp export import run.
type ImportResult struct {
	ChatJID           string `json:"chat_jid"`
	ChatLabel         string `json:"chat_label"`
	ParsedCount       int    `json:"parsed_count"`
	InsertedCount     int    `json:"inserted_count"`
	SkippedDuplicates int    `json:"skipped_duplicates"`
	OldestTS          int64  `json:"oldest_ts,omitempty"`
	NewestTS          int64  `json:"newest_ts,omitempty"`
}

type parsedMessage struct {
	ts     int64
	sender string
	text   string
}

// ImportReader parses a WhatsApp exported .txt or .zip stream and inserts messages into st.
func ImportReader(ctx context.Context, st *store.Store, chatJID, chatLabel, filename string, r io.Reader) (ImportResult, error) {
	if st == nil {
		return ImportResult{}, fmt.Errorf("store is required")
	}
	chatJID = strings.TrimSpace(chatJID)
	if chatJID == "" {
		return ImportResult{}, fmt.Errorf("chat_jid is required")
	}

	rawBytes, err := io.ReadAll(io.LimitReader(r, maxImportBytes+1))
	if err != nil {
		return ImportResult{}, fmt.Errorf("read upload: %w", err)
	}
	if len(rawBytes) > maxImportBytes {
		return ImportResult{}, fmt.Errorf("file exceeds 50MB limit")
	}

	var txtReader io.Reader
	if strings.EqualFold(filepath.Ext(filename), ".zip") || isZipHeader(rawBytes) {
		extracted, err := extractTxtFromZip(rawBytes)
		if err != nil {
			return ImportResult{}, err
		}
		txtReader = bytes.NewReader(extracted)
	} else {
		txtReader = bytes.NewReader(rawBytes)
	}

	msgs, err := parseExportText(txtReader, time.Local)
	if err != nil {
		return ImportResult{}, err
	}

	isGroup := strings.HasSuffix(chatJID, "@g.us")
	res := ImportResult{
		ChatJID:     chatJID,
		ChatLabel:   chatLabel,
		ParsedCount: len(msgs),
	}

	seenCounts := make(map[string]int, len(msgs))
	for _, m := range msgs {
		baseKey := fmt.Sprintf("%s|%d|%s|%s", chatJID, m.ts, m.sender, m.text)
		occ := seenCounts[baseKey]
		seenCounts[baseKey] = occ + 1

		sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d", baseKey, occ)))
		msgID := "import-" + hex.EncodeToString(sum[:8])
		msgType := inferMsgType(m.text)
		urlsJSON := extractURLsJSON(m.text)

		inserted, err := st.SaveMessageCounted(ctx, store.MessageRecord{
			ID:         msgID,
			ChatJID:    chatJID,
			SenderName: m.sender,
			Timestamp:  m.ts,
			Text:       m.text,
			MsgType:    msgType,
			IsGroup:    isGroup,
			ChatName:   chatLabel,
			URLs:       urlsJSON,
		})
		if err != nil {
			return res, fmt.Errorf("save imported message: %w", err)
		}
		if inserted {
			res.InsertedCount++
		} else {
			res.SkippedDuplicates++
		}
		if res.OldestTS == 0 || m.ts < res.OldestTS {
			res.OldestTS = m.ts
		}
		if m.ts > res.NewestTS {
			res.NewestTS = m.ts
		}
	}

	_ = st.UpsertDirectoryChat(ctx, store.DirectoryEntry{
		JID:           chatJID,
		Name:          chatLabel,
		IsGroup:       isGroup,
		LastMessageAt: res.NewestTS,
		Source:        "import",
		UpdatedAt:     time.Now().Unix(),
	})

	return res, nil
}

func isZipHeader(b []byte) bool {
	return len(b) >= 4 && b[0] == 'P' && b[1] == 'K' && b[2] == 0x03 && b[3] == 0x04
}

func extractTxtFromZip(raw []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("open zip archive: %w", err)
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(f.Name), ".txt") {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("open %q inside zip: %w", f.Name, err)
			}
			data, readErr := io.ReadAll(io.LimitReader(rc, maxImportBytes))
			_ = rc.Close()
			if readErr != nil {
				return nil, fmt.Errorf("read %q inside zip: %w", f.Name, readErr)
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("no .txt chat export found inside zip archive")
}

func parseExportText(r io.Reader, loc *time.Location) ([]parsedMessage, error) {
	if loc == nil {
		loc = time.Local
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	type rawLine struct {
		dateStr string
		timeStr string
		rest    string
	}
	var lines []string
	for scanner.Scan() {
		lines = append(lines, cleanInvisible(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan export text: %w", err)
	}

	// Detect date order (DMY vs MDY) across all lines in the file.
	preferMDY := detectMDY(lines)

	var out []parsedMessage
	var cur *parsedMessage

	flush := func() {
		if cur != nil {
			cur.text = strings.TrimSpace(cur.text)
			out = append(out, *cur)
			cur = nil
		}
	}

	for _, line := range lines {
		var dateStr, timeStr, rest string
		if m := reAndroidLine.FindStringSubmatch(line); len(m) == 4 {
			dateStr, timeStr, rest = m[1], m[2], m[3]
		} else if m := reIOSLine.FindStringSubmatch(line); len(m) == 4 {
			dateStr, timeStr, rest = m[1], m[2], m[3]
		}

		if dateStr != "" {
			ts, ok := parseWADateTime(dateStr, timeStr, preferMDY, loc)
			if !ok {
				if cur != nil {
					cur.text += "\n" + line
				}
				continue
			}

			// System messages don't have "Sender: text"
			colonIdx := strings.Index(rest, ": ")
			if colonIdx <= 0 {
				flush()
				continue
			}
			sender := strings.TrimSpace(rest[:colonIdx])
			body := rest[colonIdx+2:]

			flush()
			cur = &parsedMessage{
				ts:     ts,
				sender: sender,
				text:   body,
			}
			continue
		}

		if cur != nil {
			cur.text += "\n" + line
		}
	}
	flush()
	return out, nil
}

func cleanInvisible(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	replacer := strings.NewReplacer(
		"\u200e", "",
		"\u200f", "",
		"\u202a", "",
		"\u202b", "",
		"\u202c", "",
		"\u202f", " ",
		"\u00a0", " ",
		"\r", "",
	)
	return replacer.Replace(s)
}

func detectMDY(lines []string) bool {
	for _, line := range lines {
		var dateStr string
		if m := reAndroidLine.FindStringSubmatch(line); len(m) == 4 {
			dateStr = m[1]
		} else if m := reIOSLine.FindStringSubmatch(line); len(m) == 4 {
			dateStr = m[1]
		}
		if dateStr == "" {
			continue
		}
		parts := strings.Split(dateStr, "/")
		if len(parts) != 3 {
			continue
		}
		a, err1 := strconv.Atoi(parts[0])
		b, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			continue
		}
		if a > 12 {
			return false // Definitely DD/MM
		}
		if b > 12 {
			return true // Definitely MM/DD
		}
	}
	return false // Default DD/MM (Indonesian & international WA exports)
}

func parseWADateTime(dateStr, timeStr string, preferMDY bool, loc *time.Location) (int64, bool) {
	parts := strings.Split(dateStr, "/")
	if len(parts) != 3 {
		return 0, false
	}
	p0, err0 := strconv.Atoi(parts[0])
	p1, err1 := strconv.Atoi(parts[1])
	yr, err2 := strconv.Atoi(parts[2])
	if err0 != nil || err1 != nil || err2 != nil {
		return 0, false
	}
	if yr < 100 {
		yr += 2000
	}

	day, month := p0, p1
	if preferMDY {
		month, day = p0, p1
	}
	if month < 1 || month > 12 {
		month, day = day, month
	}
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return 0, false
	}

	normTime := strings.TrimSpace(strings.ReplaceAll(timeStr, ".", ":"))
	var layouts []string
	if strings.ContainsAny(normTime, "APap") {
		layouts = []string{"3:04:05 PM", "3:04 PM", "3:04:05PM", "3:04PM"}
	} else {
		layouts = []string{"15:04:05", "15:04", "3:04:05", "3:04"}
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, strings.ToUpper(normTime)); err == nil {
			dt := time.Date(yr, time.Month(month), day, t.Hour(), t.Minute(), t.Second(), 0, loc)
			return dt.Unix(), true
		}
	}
	return 0, false
}

func inferMsgType(text string) string {
	low := strings.ToLower(strings.TrimSpace(text))
	switch {
	case strings.Contains(low, "<media omitted>") || strings.Contains(low, "<media tidak disertakan>"):
		return "other"
	case strings.Contains(low, "image omitted") || strings.Contains(low, "gambar tidak disertakan"):
		return "image"
	case strings.Contains(low, "video omitted") || strings.Contains(low, "video tidak disertakan"):
		return "video"
	case strings.Contains(low, "document omitted") || strings.Contains(low, "dokumen tidak disertakan"):
		return "document"
	case strings.Contains(low, "audio omitted") || strings.Contains(low, "audio tidak disertakan"):
		return "audio"
	case strings.Contains(low, "sticker omitted") || strings.Contains(low, "stiker tidak disertakan"):
		return "sticker"
	default:
		return "text"
	}
}

func extractURLsJSON(text string) string {
	matches := reExtractURL.FindAllString(text, -1)
	if len(matches) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(matches))
	urls := make([]string, 0, len(matches))
	for _, raw := range matches {
		cleaned := strings.TrimRight(raw, ".,;:!?)")
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		urls = append(urls, cleaned)
	}
	if len(urls) == 0 {
		return ""
	}
	b, err := json.Marshal(urls)
	if err != nil {
		return ""
	}
	return string(b)
}
