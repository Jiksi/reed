package store

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseTimeParam parses a unix timestamp (seconds), RFC3339 timestamp, or
// relative duration ending in 'd' (days) or standard Go duration ('h', 'm', 's')
// relative to now.
func ParseTimeParam(raw string, now time.Time) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("empty time parameter")
	}

	// Unix seconds (positive integer)
	if secs, err := strconv.ParseInt(s, 10, 64); err == nil {
		if secs < 0 {
			return 0, fmt.Errorf("negative unix timestamp %q", raw)
		}
		return secs, nil
	}

	// Relative days like "7d"
	if strings.HasSuffix(s, "d") || strings.HasSuffix(s, "D") {
		numStr := s[:len(s)-1]
		days, err := strconv.Atoi(numStr)
		if err != nil || days < 0 {
			return 0, fmt.Errorf("invalid day duration %q", raw)
		}
		return now.Add(-time.Duration(days) * 24 * time.Hour).Unix(), nil
	}

	// Standard Go duration like "24h", "30m"
	if dur, err := time.ParseDuration(s); err == nil {
		if dur < 0 {
			return 0, fmt.Errorf("negative duration %q", raw)
		}
		return now.Add(-dur).Unix(), nil
	}

	// RFC3339 fallback
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Unix(), nil
	}

	return 0, fmt.Errorf("invalid time parameter %q", raw)
}

// SanitizeFTSQuery wraps each whitespace-separated term in double quotes and
// escapes internal double quotes so FTS5 operators or punctuation cannot break MATCH.
func SanitizeFTSQuery(q string) string {
	fields := strings.Fields(q)
	if len(fields) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(fields))
	for _, f := range fields {
		escaped := strings.ReplaceAll(f, `"`, `""`)
		quoted = append(quoted, `"`+escaped+`"`)
	}
	return strings.Join(quoted, " ")
}
