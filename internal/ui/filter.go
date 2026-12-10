package ui

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/helderberto/grove/internal/session"
	"github.com/sahilm/fuzzy"
)

type Item struct {
	Session  session.Session
	Repo     []int
	Worktree []int
	Branch   []int
	Title    []int
	Prompt   []int
	Last     []int
	Words    []string
	Header   bool
	Group    string
	Count    int
}

type haystack []session.Session

func (h haystack) Len() int { return len(h) }

func (h haystack) String(i int) string {
	s := h[i]
	return strings.Join([]string{s.Repo, s.Worktree, s.Branch, s.Title, s.FirstPrompt, s.LastPrompt}, " ")
}

type FilterOptions struct {
	Query string
	Now   time.Time
}

func Filter(list []session.Session, opts FilterOptions) []Item {
	terms, words := parseQuery(opts.Query, opts.Now)
	if len(terms) > 0 {
		var kept []session.Session
		for _, s := range list {
			if matchesTerms(s, terms) {
				kept = append(kept, s)
			}
		}
		list = kept
	}
	if len(words) == 0 {
		items := make([]Item, len(list))
		for i, s := range list {
			items[i] = Item{Session: s}
		}
		return items
	}
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	matches := fuzzy.FindFrom(strings.Join(words, ""), haystack(list))
	hit := make(map[int]fuzzy.Match, len(matches))
	for _, m := range matches {
		hit[m.Index] = m
	}
	var items, transcript []Item
	for i, s := range list {
		if m, ok := hit[i]; ok {
			items = append(items, split(s, m))
		} else if inTranscript(s, words) {
			transcript = append(transcript, Item{Session: s})
		}
	}
	items = append(items, transcript...)
	for i := range items {
		items[i].Words = words
	}
	return items
}

func inTranscript(s session.Session, words []string) bool {
	for _, w := range words {
		if !strings.Contains(s.Text, w) {
			return false
		}
	}
	return true
}

func split(s session.Session, m fuzzy.Match) Item {
	text := haystack{s}.String(0)
	runes := runeIndexes(text, m.MatchedIndexes)
	it := Item{Session: s}
	fields := []struct {
		text string
		dst  *[]int
	}{{s.Repo, &it.Repo}, {s.Worktree, &it.Worktree}, {s.Branch, &it.Branch}, {s.Title, &it.Title}, {s.FirstPrompt, &it.Prompt}, {s.LastPrompt, &it.Last}}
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
