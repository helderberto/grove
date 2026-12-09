package release

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	versionHeading = regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`)
	unreleasedLink = regexp.MustCompile(`(?m)^\[Unreleased\]: (.+)/compare/v[^.]+\.[^.]+\.[^.]+\.\.\.HEAD$`)
)

func Next(current, unreleased string) (string, error) {
	parts := strings.Split(current, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("bad version %q", current)
	}
	nums := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return "", fmt.Errorf("bad version %q", current)
		}
		nums[i] = n
	}
	has := func(section string) bool { return strings.Contains(unreleased, "### "+section) }
	switch {
	case strings.TrimSpace(unreleased) == "":
		return "", errors.New("nothing under [Unreleased]")
	case has("Removed") && nums[0] > 0:
		return fmt.Sprintf("%d.0.0", nums[0]+1), nil
	case has("Removed") || has("Added") || has("Changed") || has("Deprecated"):
		return fmt.Sprintf("%d.%d.0", nums[0], nums[1]+1), nil
	default:
		return fmt.Sprintf("%d.%d.%d", nums[0], nums[1], nums[2]+1), nil
	}
}

func Cut(changelog string, day time.Time) (string, string, error) {
	const head = "## [Unreleased]\n"
	start := strings.Index(changelog, head)
	latest := versionHeading.FindStringSubmatchIndex(changelog)
	if start < 0 || latest == nil {
		return "", "", errors.New("changelog needs [Unreleased] and a released version")
	}
	current := changelog[latest[2]:latest[3]]
	body := strings.TrimSpace(changelog[start+len(head) : latest[0]])
	version, err := Next(current, body)
	if err != nil {
		return "", "", err
	}
	section := fmt.Sprintf("%s\n## [%s] - %s\n\n%s\n\n", head, version, day.Format("2006-01-02"), body)
	out := changelog[:start] + section + changelog[latest[0]:]
	m := unreleasedLink.FindStringSubmatch(out)
	if m == nil {
		return "", "", errors.New("changelog needs an [Unreleased] compare link")
	}
	links := fmt.Sprintf("[Unreleased]: %[1]s/compare/v%[2]s...HEAD\n[%[2]s]: %[1]s/compare/v%[3]s...v%[2]s", m[1], version, current)
	return strings.Replace(out, m[0], links, 1), version, nil
}

func Notes(changelog, tag string) (string, error) {
	version := strings.TrimPrefix(tag, "v")
	head := "## [" + version + "]"
	start := strings.Index(changelog, head)
	if start < 0 {
		return "", fmt.Errorf("no %s in the changelog", head)
	}
	rest := changelog[start+len(head):]
	rest = rest[strings.Index(rest, "\n")+1:]
	end := strings.Index(rest, "\n## [")
	if end < 0 {
		end = strings.Index(rest, "\n[Unreleased]:")
	}
	if end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest) + "\n", nil
}
