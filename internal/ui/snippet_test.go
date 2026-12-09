package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSnippet(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("filler ", 40)
	cases := []struct {
		name  string
		text  string
		words []string
		want  string
		hits  []int
		ok    bool
	}{
		{"short text kept whole", "fix the parser", []string{"parser"}, "fix the parser", []int{8, 9, 10, 11, 12, 13}, true},
		{"first hit of any word wins", "alpha beta gamma", []string{"gamma", "beta"}, "alpha beta gamma", []int{6, 7, 8, 9, 11, 12, 13, 14, 15}, true},
		{"no words", "text", nil, "", nil, false},
		{"no hit", "text", []string{"zzz"}, "", nil, false},
		{"ellipses around long text", long + "needle " + long, []string{"needle"}, "", nil, true},
		{"multibyte", "café résumé", []string{"résumé"}, "café résumé", []int{5, 6, 7, 8, 9, 10}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, hits, ok := snippet(c.text, c.words)
			assert.Equal(t, c.ok, ok)
			if c.want != "" {
				assert.Equal(t, c.want, got)
				assert.Equal(t, c.hits, hits)
			}
		})
	}
}

func TestSnippetWindow(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("filler ", 40)
	got, hits, ok := snippet(long+"needle "+long, []string{"needle"})
	assert.True(t, ok)
	assert.True(t, strings.HasPrefix(got, "…"))
	assert.True(t, strings.HasSuffix(got, "…"))
	assert.Less(t, len([]rune(got)), 200)
	runes := []rune(got)
	var marked []rune
	for _, i := range hits {
		marked = append(marked, runes[i])
	}
	assert.Equal(t, "needle", string(marked))
}
