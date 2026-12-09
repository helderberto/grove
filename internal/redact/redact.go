package redact

import (
	"regexp"
	"unicode"
)

const placeholder = "[redacted]"

type pattern struct {
	re   *regexp.Regexp
	keep func(match string) bool
}

var patterns = []pattern{
	{re: regexp.MustCompile(`-----BEGIN [A-Z ]*KEY-----(?s:.*?)-----END [A-Z ]*KEY-----`)},
	{re: regexp.MustCompile(`-----BEGIN [A-Z ]*KEY-----`)},
	{re: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`)},
	{re: regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}`)},
	{re: regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`)},
	{re: regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	{re: regexp.MustCompile(`\b(?:AKIA|ASIA)[A-Z0-9]{16}\b`)},
	{re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{4,}\.[A-Za-z0-9_-]{4,}\.[A-Za-z0-9_-]*`)},
	{re: regexp.MustCompile(`\b[0-9a-fA-F]{32,}\b`)},
	{re: regexp.MustCompile(`[A-Za-z0-9+/_]{32,}={0,2}`), keep: looksLikeWord},
}

func Text(s string) string {
	for _, p := range patterns {
		s = p.re.ReplaceAllStringFunc(s, func(m string) string {
			if p.keep != nil && p.keep(m) {
				return m
			}
			return placeholder
		})
	}
	return s
}

// Paths and identifiers are long too, but real keys mix digits with both letter cases.
func looksLikeWord(m string) bool {
	var digit, upper, lower bool
	for _, r := range m {
		digit = digit || unicode.IsDigit(r)
		upper = upper || unicode.IsUpper(r)
		lower = lower || unicode.IsLower(r)
	}
	return !digit || !upper || !lower
}
