package gemini

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectRoots(t *testing.T) {
	roots := projectRoots("testdata")
	cases := map[string]string{
		"repo-one":   "/synthetic/repo-one",
		"abc123hash": "/synthetic/repo-three",
		"repo-two":   "",
	}
	for slug, want := range cases {
		assert.Equal(t, want, roots.cwd(slug), "slug %s", slug)
	}
}

func TestProjectRootsMissingDir(t *testing.T) {
	assert.Empty(t, projectRoots(t.TempDir()).cwd("x"))
}
