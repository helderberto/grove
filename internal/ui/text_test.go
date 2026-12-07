package ui

import (
	"testing"
	"time"
)

func TestRelativeTime(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	cases := map[time.Duration]string{
		10 * time.Second:     "now",
		5 * time.Minute:      "5m",
		3 * time.Hour:        "3h",
		30 * time.Hour:       "1d",
		10 * 24 * time.Hour:  "1w",
		90 * 24 * time.Hour:  "3mo",
		800 * 24 * time.Hour: "2y",
	}
	for d, want := range cases {
		if got := relativeTime(now, now.Add(-d)); got != want {
			t.Errorf("%v: got %q want %q", d, got, want)
		}
	}
	if got := relativeTime(now, time.Time{}); got != "-" {
		t.Errorf("zero: %q", got)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", 4); got != "abc…" {
		t.Errorf("got %q", got)
	}
	if got := truncate("abc", 4); got != "abc" {
		t.Errorf("got %q", got)
	}
	if got := truncate("abc", 0); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestHighlightKeepsText(t *testing.T) {
	got := Branch.highlight("hello", []int{0, 4}, nil)
	if got != "hello" {
		t.Errorf("got %q", got)
	}
}
