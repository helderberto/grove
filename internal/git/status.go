package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Status struct {
	Branch        string
	Upstream      string
	Ahead, Behind int
	Files         []FileChange
}

type FileChange struct {
	Code string
	Path string
}

func ReadStatus(ctx context.Context, dir string) (Status, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain=v2", "--branch").Output()
	if err != nil {
		return Status{}, err
	}
	return ParseStatus(string(out)), nil
}

// Paths may contain spaces, so each entry type is split into its fixed field count.
var entryFields = map[string]int{"1": 9, "2": 10, "u": 11, "?": 2}

func ParseStatus(porcelain string) Status {
	var s Status
	for line := range strings.SplitSeq(porcelain, "\n") {
		kind, rest, _ := strings.Cut(line, " ")
		if kind == "#" {
			s.parseHeader(rest)
			continue
		}
		n, ok := entryFields[kind]
		if !ok {
			continue
		}
		fields := strings.SplitN(line, " ", n)
		if len(fields) < n {
			continue
		}
		path, _, _ := strings.Cut(fields[n-1], "\t")
		s.Files = append(s.Files, FileChange{Code: code(kind, fields[1]), Path: path})
	}
	return s
}

func (s *Status) parseHeader(header string) {
	key, value, _ := strings.Cut(header, " ")
	switch key {
	case "branch.head":
		s.Branch = value
	case "branch.upstream":
		s.Upstream = value
	case "branch.ab":
		_, _ = fmt.Sscanf(value, "+%d -%d", &s.Ahead, &s.Behind)
	}
}

func code(kind, xy string) string {
	switch kind {
	case "?":
		return "?"
	case "u":
		return "U"
	}
	if xy[0] != '.' {
		return xy[:1]
	}
	return xy[1:2]
}
