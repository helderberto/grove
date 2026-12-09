package cli

import (
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

func TestInlineFlags(t *testing.T) {
	cases := []struct {
		args []string
		want PickOptions
	}{
		{nil, PickOptions{Height: 15, Keymap: "default"}},
		{[]string{"--inline"}, PickOptions{Inline: true, Height: 15, Keymap: "default"}},
		{[]string{"--inline", "--height", "10"}, PickOptions{Inline: true, Height: 10, Keymap: "default"}},
		{[]string{"--height", "20"}, PickOptions{Inline: true, Height: 20, Keymap: "default"}},
		{[]string{"--inline", "--all"}, PickOptions{Inline: true, Height: 15, ShowGone: true, Keymap: "default"}},
	}
	for _, c := range cases {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		if code := Run(t.Context(), c.args, h.env); code != 0 {
			t.Fatalf("%v: code %d: %s", c.args, code, h.errOut.String())
		}
		c.want.Theme = ui.Branch
		if h.picked.opts != c.want {
			t.Errorf("%v: got %+v want %+v", c.args, h.picked.opts, c.want)
		}
	}
}

func TestInvalidHeight(t *testing.T) {
	for _, args := range [][]string{
		{"--inline", "--height", "0"},
		{"--inline", "--height", "-3"},
		{"--inline", "--height", "6"},
		{"--inline", "--height", "abc"},
	} {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		if code := Run(t.Context(), args, h.env); code != 2 {
			t.Errorf("%v: code %d", args, code)
		}
		if h.picked.ran {
			t.Errorf("%v: picker should not run", args)
		}
		if !strings.Contains(h.errOut.String(), "height") {
			t.Errorf("%v: stderr %q", args, h.errOut.String())
		}
	}
}
