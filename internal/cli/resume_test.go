package cli

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLauncherResume(t *testing.T) {
	var gotDir, gotPath string
	var gotArgv []string
	l := Launcher{
		Chdir:    func(d string) error { gotDir = d; return nil },
		LookPath: func(n string) (string, error) { return "/bin/" + n, nil },
		Exec: func(path string, argv []string) error {
			gotPath, gotArgv = path, argv
			return nil
		},
	}
	require.NoError(t, l.Resume([]string{"claude", "--resume", "abc"}, "/w/x"))
	assert.Equal(t, "/w/x", gotDir)
	assert.Equal(t, "/bin/claude", gotPath)
	assert.Equal(t, []string{"claude", "--resume", "abc"}, gotArgv)
}

func TestLauncherResumeErrors(t *testing.T) {
	boom := errors.New("boom")
	ok := Launcher{
		Chdir:    func(string) error { return nil },
		LookPath: func(string) (string, error) { return "/x", nil },
		Exec:     func(string, []string) error { return nil },
	}
	noDir := ok
	noDir.Chdir = func(string) error { return boom }
	noBin := ok
	noBin.LookPath = func(string) (string, error) { return "", boom }
	for name, l := range map[string]Launcher{"chdir": noDir, "lookpath": noBin} {
		require.ErrorIs(t, l.Resume([]string{"claude"}, "/w"), boom, name)
	}
	assert.Error(t, ok.Resume(nil, "/w"), "empty command should fail")
}
