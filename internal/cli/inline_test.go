package cli

import (
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		require.Equal(t, 0, Run(t.Context(), c.args, h.env), "%v: %s", c.args, h.errOut.String())
		c.want.Theme = ui.Branch
		require.NotNil(t, h.picked.opts.Auto)
		h.picked.opts.Auto = nil
		assert.Equal(t, c.want, h.picked.opts, "%v", c.args)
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
		assert.Equal(t, 2, Run(t.Context(), args, h.env), "%v", args)
		assert.False(t, h.picked.ran, "%v: picker should not run", args)
		assert.Contains(t, h.errOut.String(), "height", "%v", args)
	}
}
