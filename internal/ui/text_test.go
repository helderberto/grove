package ui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
		assert.Equal(t, want, relativeTime(now, now.Add(-d)), "duration %v", d)
	}
	assert.Equal(t, "-", relativeTime(now, time.Time{}), "zero")
}

func TestTruncate(t *testing.T) {
	assert.Equal(t, "abc…", truncate("abcdef", 4))
	assert.Equal(t, "abc", truncate("abc", 4))
	assert.Empty(t, truncate("abc", 0))
}

func TestHighlightKeepsText(t *testing.T) {
	assert.Equal(t, "hello", Branch.highlight("hello", []int{0, 4}, nil))
}
