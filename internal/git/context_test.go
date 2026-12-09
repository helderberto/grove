package git

import (
	"context"
	"errors"
	"testing"
)

func TestCommandsStopWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dir := t.TempDir()
	tree := Tree{Name: "feat", Path: dir + "/.claude/worktrees/feat"}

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
			if err := c.run(); !errors.Is(err, context.Canceled) {
				t.Errorf("got %v, want context.Canceled", err)
			}
		})
	}
	if Dirty(ctx, dir) {
		t.Error("dirty: want false when cancelled")
	}
}
