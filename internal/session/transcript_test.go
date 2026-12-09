package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTranscript(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		add  func(*Transcript)
		want string
	}{
		{"empty", func(*Transcript) {}, ""},
		{"turns", func(tr *Transcript) {
			tr.Add("user", "  fix\n the bug ")
			tr.Add("assistant", "done")
		}, "user: fix the bug\nassistant: done\n"},
		{"blank skipped", func(tr *Transcript) { tr.Add("user", " \n ") }, ""},
		{"files deduped", func(tr *Transcript) {
			tr.AddFile("/r/a.go")
			tr.AddFile("/r/a.go")
			tr.AddFile("")
			tr.AddFile("/r/b.go")
		}, "files touched: /r/a.go, /r/b.go\n"},
		{"turns then files", func(tr *Transcript) {
			tr.AddFile("/r/a.go")
			tr.Add("user", "hi")
		}, "user: hi\nfiles touched: /r/a.go\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var tr Transcript
			tc.add(&tr)
			assert.Equal(t, tc.want, tr.String())
		})
	}
}
