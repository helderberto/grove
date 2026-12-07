package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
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
			if i.Live != c.live || i.Gone != c.gone {
				t.Errorf("status %q %q", i.Live, i.Gone)
			}
			all := i.Live + i.Gone + i.Worktree + i.Branch + i.Agent
			if hasPUA(all) != c.wantPUA {
				t.Errorf("PUA %v in %q", !c.wantPUA, all)
			}
			if c.nerd && (i.Worktree == "" || i.Branch == "" || i.Agent == "") {
				t.Errorf("missing nerd glyph %+v", i)
			}
		})
	}
}

func TestIconsStatus(t *testing.T) {
	i := IconSet(false)
	if i.Status(session.StatusLive) != "●" || i.Status(session.StatusGone) != "○" {
		t.Error("status icons")
	}
}

func TestIconsPrefix(t *testing.T) {
	cases := []struct{ icon, value, want string }{
		{"", "main", "main"},
		{"\ue725", "main", "\ue725 main"},
	}
	for _, c := range cases {
		if got := prefix(c.icon, c.value); got != c.want {
			t.Errorf("got %q want %q", got, c.want)
		}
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
		if got := shift(c.idx, c.icon); fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%q: got %v want %v", c.icon, got, c.want)
		}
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
			if hasPUA(out) != c.wantPUA {
				t.Errorf("PUA %v:\n%s", !c.wantPUA, out)
			}
			if c.icons && !strings.Contains(out, IconSet(true).Branch+" main") {
				t.Errorf("branch icon missing:\n%s", out)
			}
		})
	}
}
