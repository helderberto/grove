package ui

import (
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
)

func hasPUA(s string) bool {
	for _, r := range s {
		if r >= 0xE000 && r <= 0xF8FF {
			return true
		}
	}
	return false
}

func TestIconSet(t *testing.T) {
	cases := []struct {
		name    string
		nerd    bool
		live    string
		gone    string
		wantPUA bool
	}{
		{"plain", false, "●", "○", false},
		{"nerd", true, "\uf111", "\uf10c", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i := IconSet(c.nerd)
			assert.Equal(t, c.live, i.Live)
			assert.Equal(t, c.gone, i.Gone)
			all := i.Live + i.Gone + i.Worktree + i.Branch + i.Agent
			assert.Equal(t, c.wantPUA, hasPUA(all), "PUA in %q", all)
			if c.nerd {
				assert.NotEmpty(t, i.Worktree)
				assert.NotEmpty(t, i.Branch)
				assert.NotEmpty(t, i.Agent)
			}
		})
	}
}

func TestIconsStatus(t *testing.T) {
	i := IconSet(false)
	assert.Equal(t, "●", i.Status(session.StatusLive))
	assert.Equal(t, "○", i.Status(session.StatusGone))
}

func TestIconsPrefix(t *testing.T) {
	cases := []struct{ icon, value, want string }{
		{"", "main", "main"},
		{"\ue725", "main", "\ue725 main"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, prefix(c.icon, c.value))
	}
}

func TestIconsShift(t *testing.T) {
	cases := []struct {
		icon string
		idx  []int
		want []int
	}{
		{"", []int{0, 2}, []int{0, 2}},
		{"", []int{0, 2}, []int{2, 4}},
		{"", nil, nil},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, shift(c.idx, c.icon), "icon %q", c.icon)
	}
}

func TestViewIcons(t *testing.T) {
	cases := []struct {
		name    string
		icons   bool
		wantPUA bool
	}{
		{"plain", false, false},
		{"nerd", true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := newModel(Options{ShowGone: true, Icons: c.icons}).View()
			assert.Equal(t, c.wantPUA, hasPUA(out), out)
			if c.icons {
				assert.Contains(t, out, IconSet(true).Branch+" main")
			}
		})
	}
}
