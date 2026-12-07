package cli

import (
	"errors"
	"reflect"
	"testing"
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
	if err := l.Resume([]string{"claude", "--resume", "abc"}, "/w/x"); err != nil {
		t.Fatal(err)
	}
	if gotDir != "/w/x" || gotPath != "/bin/claude" || !reflect.DeepEqual(gotArgv, []string{"claude", "--resume", "abc"}) {
		t.Errorf("%q %q %v", gotDir, gotPath, gotArgv)
	}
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
		if err := l.Resume([]string{"claude"}, "/w"); !errors.Is(err, boom) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := ok.Resume(nil, "/w"); err == nil {
		t.Error("empty command should fail")
	}
}
