package ui

import (
	"slices"
	"strings"
)

const (
	snippetBefore = 40
	snippetAfter  = 100
	ellipsis      = "…"
)

func snippet(text string, words []string) (string, []int, bool) {
	first := -1
	for _, w := range words {
		if i := strings.Index(text, w); i >= 0 && (first < 0 || i < first) {
			first = i
		}
	}
	if first < 0 {
		return "", nil, false
	}
	runes := []rune(text)
	at := len([]rune(text[:first]))
	start, end := max(at-snippetBefore, 0), min(at+snippetAfter, len(runes))
	window := string(runes[start:end])
	var hits []int
	for _, w := range words {
		hits = append(hits, occurrences(window, w)...)
	}
	out := window
	shift := 0
	if start > 0 {
		out = ellipsis + out
		shift = 1
	}
	if end < len(runes) {
		out += ellipsis
	}
	for i := range hits {
		hits[i] += shift
	}
	slices.Sort(hits)
	return out, slices.Compact(hits), true
}

func occurrences(window, word string) []int {
	var out []int
	for from := 0; from < len(window); {
		i := strings.Index(window[from:], word)
		if i < 0 {
			break
		}
		base := len([]rune(window[:from+i]))
		for k := range len([]rune(word)) {
			out = append(out, base+k)
		}
		from += i + len(word)
	}
	return out
}
