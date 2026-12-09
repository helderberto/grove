package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/helderberto/grove/internal/release"
)

type env struct {
	Dir    string
	Now    func() time.Time
	Stdout io.Writer
}

func main() {
	if err := run(os.Args[1:], env{Dir: ".", Now: time.Now, Stdout: os.Stdout}); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(args []string, e env) error {
	path := filepath.Join(e.Dir, "CHANGELOG.md")
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "cut":
		out, version, err := release.Cut(string(body), e.Now())
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil { //nolint:gosec // CHANGELOG.md is a committed file
			return err
		}
		_, err = fmt.Fprintln(e.Stdout, version)
		return err
	case len(args) == 2 && args[0] == "notes":
		notes, err := release.Notes(string(body), args[1])
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(e.Stdout, notes)
		return err
	}
	return errors.New("usage: release cut | release notes <tag>")
}
