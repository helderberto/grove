package llms

import (
	"os"
	"strings"
	"testing"
)

func TestFullDropsHTMLLines(t *testing.T) {
	got := Full(Sources{Readme: "<p align=\"center\"><img src=\"b.png\"></p>\n\n# grove\n\nbody\n", Contributing: "# Contributing\n"})
	if strings.Contains(got, "<img") {
		t.Errorf("html kept: %q", got)
	}
	for _, want := range []string{"# grove\n\nbody", "# Contributing"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

func TestIndexLinksFullDocs(t *testing.T) {
	got := Index()
	for _, want := range []string{"# grove\n", "> ", "/llms-full.txt", "README.md", "CHANGELOG.md"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

func TestCommittedFilesAreCurrent(t *testing.T) {
	src, err := Read("../..")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{"../../site/public/llms.txt": Index(), "../../site/public/llms-full.txt": Full(src)}
	for path, want := range cases {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s is stale: run make site-docs", path)
		}
	}
}
