package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesBothFiles(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "# grove\n")
	write("CONTRIBUTING.md", "# Contributing\n")
	if err := os.MkdirAll(filepath.Join(root, "site", "public"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := run(root); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"llms.txt": "/llms-full.txt", "llms-full.txt": "# Contributing"} {
		body, err := os.ReadFile(filepath.Join(root, "site", "public", name))
		if err != nil || !strings.Contains(string(body), want) {
			t.Errorf("%s: %q %v", name, body, err)
		}
	}
}

func TestRunErrors(t *testing.T) {
	cases := map[string]func(root string){
		"no readme": func(string) {},
		"no public folder": func(root string) {
			_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("x"), 0o644)
			_ = os.WriteFile(filepath.Join(root, "CONTRIBUTING.md"), []byte("x"), 0o644)
		},
	}
	for name, prepare := range cases {
		root := t.TempDir()
		prepare(root)
		if err := run(root); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
