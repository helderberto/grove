package ui

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sahilm/fuzzy"

	"github.com/helderberto/grove/internal/session"
)

type Item struct {
	Session  session.Session
	Repo     []int
	Worktree []int
	Branch   []int
	Prompt   []int
	Last     []int
	Header   bool
	Group    string
	Count    int
}

type haystack []session.Session

func (h haystack) Len() int { return len(h) }

func (h haystack) String(i int) string {
	s := h[i]
	return strings.Join([]string{s.Repo, s.Worktree, s.Branch, s.FirstPrompt, s.LastPrompt}, " ")
}

type FilterOptions struct {
	Query string
	Now   time.Time
}

func Filter(list []session.Session, opts FilterOptions) []Item {
	terms, pattern := parseQuery(opts.Query, opts.Now)
	if len(terms) > 0 {
		var kept []session.Session
		for _, s := range list {
			if matchesTerms(s, terms) {
				kept = append(kept, s)
			}
		}
		list = kept
	}
	if pattern == "" {
		items := make([]Item, len(list))
		for i, s := range list {
			items[i] = Item{Session: s}
		}
		return items
	}
	matches := fuzzy.FindFrom(pattern, haystack(list))
	hit := make(map[int]fuzzy.Match, len(matches))
	for _, m := range matches {
		hit[m.Index] = m
	}
	var items []Item
	for i, s := range list {
		if m, ok := hit[i]; ok {
			items = append(items, split(s, m))
		}
	}
	return items
}

func split(s session.Session, m fuzzy.Match) Item {
	text := haystack{s}.String(0)
	runes := runeIndexes(text, m.MatchedIndexes)
	it := Item{Session: s}
	fields := []struct {
		text string
		dst  *[]int
	}{{s.Repo, &it.Repo}, {s.Worktree, &it.Worktree}, {s.Branch, &it.Branch}, {s.FirstPrompt, &it.Prompt}, {s.LastPrompt, &it.Last}}
	start := 0
	for _, f := range fields {
		end := start + utf8.RuneCountInString(f.text)
		for _, r := range runes {
			if r >= start && r < end {
				*f.dst = append(*f.dst, r-start)
			}
		}
		start = end + 1
	}
	return it
}

func runeIndexes(text string, byteIdx []int) []int {
	out := make([]int, 0, len(byteIdx))
	for _, b := range byteIdx {
		out = append(out, utf8.RuneCountInString(text[:b]))
	}
	return out
}
