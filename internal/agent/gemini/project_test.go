package gemini

import "testing"

func TestProjectRoots(t *testing.T) {
	roots := projectRoots("testdata")
	cases := map[string]string{
		"repo-one":   "/synthetic/repo-one",
		"abc123hash": "/synthetic/repo-three",
		"repo-two":   "",
	}
	for slug, want := range cases {
		if got := roots.cwd(slug); got != want {
			t.Errorf("%s: got %q want %q", slug, got, want)
		}
	}
}

func TestProjectRootsMissingDir(t *testing.T) {
	if got := projectRoots(t.TempDir()).cwd("x"); got != "" {
		t.Errorf("got %q", got)
	}
}
