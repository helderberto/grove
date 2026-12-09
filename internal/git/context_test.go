package git

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommandsStopWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dir := t.TempDir()
	tree := Tree{Name: "feat", Main: dir, Path: dir + "/.claude/worktrees/feat"}

	cases := []struct {
		name string
		run  func() error
	}{
		{"list", func() error { _, err := List(ctx, dir); return err }},
		{"status", func() error { _, err := ReadStatus(ctx, dir); return err }},
		{"remove", func() error { return Remove(ctx, tree) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.ErrorIs(t, c.run(), context.Canceled)
		})
	}
	assert.False(t, Dirty(ctx, dir), "dirty: want false when cancelled")
}
