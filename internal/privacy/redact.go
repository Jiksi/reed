package privacy

import (
	"regexp"
	"strings"
	"sync"
)

var (
	reCard = regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`)
	reOTP  = regexp.MustCompile(`(?i)\b(?:otp|kode(?:\s+verifikasi)?|code)\D{0,20}\d{4,8}\b`)
	reTok  = regexp.MustCompile(`(?i)([?&](?:token|key|apikey|access_token)=)[^&\s]+`)
)

// Redactor masks sensitive patterns and truncates long message text before output.
type Redactor struct {
	mu          sync.RWMutex
	CardNumbers bool
	OTP         bool
	keywords    []string
	reKeywords  *regexp.Regexp
	MaxTextLen  int
}

func compileKeywords(keywords []string) ([]string, *regexp.Regexp) {
	var clean []string
	var escaped []string
	for _, kw := range keywords {
		kw = strings.TrimSpace(kw)
		if kw != "" {
			clean = append(clean, kw)
			escaped = append(escaped, regexp.QuoteMeta(kw))
		}
	}
	if len(escaped) == 0 {
		return clean, nil
	}
	reKw := regexp.MustCompile(`(?i)\b(?:` + strings.Join(escaped, "|") + `)\s*[:=]?\s*\S+`)
	return clean, reKw
}

// NewRedactor creates a Redactor from config options.
func NewRedactor(cardNumbers, otp bool, keywords []string, maxTextLen int) *Redactor {
	clean, reKw := compileKeywords(keywords)
	if maxTextLen <= 0 {
		maxTextLen = 1000
	}
	return &Redactor{
		CardNumbers: cardNumbers,
		OTP:         otp,
		keywords:    clean,
		reKeywords:  reKw,
		MaxTextLen:  maxTextLen,
	}
}

// Update hot-reloads redaction rules in place.
func (r *Redactor) Update(cardNumbers, otp bool, keywords []string, maxTextLen int) {
	if r == nil {
		return
	}
	clean, reKw := compileKeywords(keywords)
	if maxTextLen <= 0 {
		maxTextLen = 1000
	}
	r.mu.Lock()
	r.CardNumbers = cardNumbers
	r.OTP = otp
	r.keywords = clean
	r.reKeywords = reKw
	r.MaxTextLen = maxTextLen
	r.mu.Unlock()
}

// GetConfig returns a snapshot of the active redaction configuration.
func (r *Redactor) GetConfig() (cardNumbers, otp bool, keywords []string, maxTextLen int) {
	if r == nil {
		return false, false, nil, 1000
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	kwCopy := make([]string, len(r.keywords))
	copy(kwCopy, r.keywords)
	return r.CardNumbers, r.OTP, kwCopy, r.MaxTextLen
}

func redactCardNumbers(s string) string {
	idxs := reCard.FindAllStringIndex(s, -1)
	if len(idxs) == 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	prev := 0
	for _, m := range idxs {
		start, end := m[0], m[1]
		if start > 0 && s[start-1] == '@' {
			continue
		}
		b.WriteString(s[prev:start])
		b.WriteString("[REDACTED-CARD]")
		prev = end
	}
	if prev == 0 {
		return s
	}
	b.WriteString(s[prev:])
	return b.String()
}

// Redact masks sensitive patterns in s.
func (r *Redactor) Redact(s string) string {
	if r == nil {
		return s
	}
	r.mu.RLock()
	cardNumbers := r.CardNumbers
	otp := r.OTP
	reKeywords := r.reKeywords
	r.mu.RUnlock()

	if cardNumbers {
		s = redactCardNumbers(s)
	}
	if otp {
		s = reOTP.ReplaceAllString(s, "[REDACTED-OTP]")
	}
	if reKeywords != nil {
		s = reKeywords.ReplaceAllString(s, "[REDACTED-SENSITIVE]")
	}
	s = reTok.ReplaceAllString(s, "${1}[REDACTED]")
	return s
}

// SanitizeOutput applies Redact followed by Truncate.
func (r *Redactor) SanitizeOutput(s string) string {
	if r == nil {
		return s
	}
	r.mu.RLock()
	maxLen := r.MaxTextLen
	r.mu.RUnlock()
	return Truncate(r.Redact(s), maxLen)
}

// Truncate shortens s to at most max runes, appending "…" if truncated.
func Truncate(s string, max int) string {
	if max <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}
