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

func TestResumeOutcomes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, agent, stderr string
		fail                error
		code                int
	}{
		{name: "resumes with the session's agent", agent: "claude"},
		{name: "reports a failed resume", agent: "claude", fail: errors.New("boom"), code: 1, stderr: "grove: boom"},
		{name: "reports an unknown agent", agent: "nope", code: 1, stderr: `grove: no agent "nope"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(fakeAgent{name: "claude"})
			h.env.Resume = func([]string, string) error { return c.fail }
			chosen := live
			chosen.Agent = c.agent
			assert.Equal(t, c.code, resume(chosen, h.env))
			assert.Contains(t, h.errOut.String(), c.stderr)
		})
	}
}

func TestDefaultLauncherUsesTheOS(t *testing.T) {
	t.Parallel()
	l := DefaultLauncher()
	require.NotNil(t, l.Chdir)
	require.NotNil(t, l.LookPath)
	require.NotNil(t, l.Exec)
	_, err := l.LookPath("go")
	assert.NoError(t, err)
}
