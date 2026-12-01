package privacy

import (
	"regexp"
	"strings"
)

var (
	reCard = regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`)
	reOTP  = regexp.MustCompile(`(?i)\b(?:otp|kode(?:\s+verifikasi)?|code)\D{0,20}\d{4,8}\b`)
	reTok  = regexp.MustCompile(`(?i)([?&](?:token|key|apikey|access_token)=)[^&\s]+`)
)

// Redactor masks sensitive patterns and truncates long message text before output.
type Redactor struct {
	CardNumbers bool
	OTP         bool
	reKeywords  *regexp.Regexp
	MaxTextLen  int
}

// NewRedactor creates a Redactor from config options.
func NewRedactor(cardNumbers, otp bool, keywords []string, maxTextLen int) *Redactor {
	var reKw *regexp.Regexp
	if len(keywords) > 0 {
		escaped := make([]string, 0, len(keywords))
		for _, kw := range keywords {
			kw = strings.TrimSpace(kw)
			if kw != "" {
				escaped = append(escaped, regexp.QuoteMeta(kw))
			}
		}
		if len(escaped) > 0 {
			reKw = regexp.MustCompile(`(?i)\b(?:` + strings.Join(escaped, "|") + `)\s*[:=]?\s*\S+`)
		}
	}
	if maxTextLen <= 0 {
		maxTextLen = 1000
	}
	return &Redactor{
		CardNumbers: cardNumbers,
		OTP:         otp,
		reKeywords:  reKw,
		MaxTextLen:  maxTextLen,
	}
}

// Redact masks sensitive patterns in s.
func (r *Redactor) Redact(s string) string {
	if r == nil {
		return s
	}
	if r.CardNumbers {
		s = reCard.ReplaceAllString(s, "[REDACTED-CARD]")
	}
	if r.OTP {
		s = reOTP.ReplaceAllString(s, "[REDACTED-OTP]")
	}
	if r.reKeywords != nil {
		s = r.reKeywords.ReplaceAllString(s, "[REDACTED-SENSITIVE]")
	}
	s = reTok.ReplaceAllString(s, "${1}[REDACTED]")
	return s
}

// SanitizeOutput applies Redact followed by Truncate.
func (r *Redactor) SanitizeOutput(s string) string {
	if r == nil {
		return s
	}
	return Truncate(r.Redact(s), r.MaxTextLen)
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
