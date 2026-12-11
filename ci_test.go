package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const proposalDir = "docs/proposals/github"

type ciStep struct {
	Uses string            `yaml:"uses"`
	With map[string]string `yaml:"with"`
}

type ciJob struct {
	If      string   `yaml:"if"`
	Needs   []string `yaml:"needs"`
	RunsOn  string   `yaml:"runs-on"`
	Timeout int      `yaml:"timeout-minutes"`
	Steps   []ciStep `yaml:"steps"`
}

type ciWorkflow struct {
	Permissions map[string]string `yaml:"permissions"`
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress bool   `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Jobs map[string]ciJob `yaml:"jobs"`
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func loadCI(t *testing.T) (ciWorkflow, string) {
	t.Helper()
	raw := readFile(t, proposalDir+"/workflows/ci.yml")
	var w ciWorkflow
	if err := yaml.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	return w, raw
}

func TestCIWorkflowSettings(t *testing.T) {
	w, _ := loadCI(t)
	if w.Permissions["contents"] != "read" {
		t.Errorf("permissions.contents = %q, want read", w.Permissions["contents"])
	}
	if w.Concurrency.Group == "" || !w.Concurrency.CancelInProgress {
		t.Errorf("concurrency = %+v, want a group with cancel-in-progress", w.Concurrency)
	}
	for name, job := range w.Jobs {
		if job.Timeout <= 0 {
			t.Errorf("job %s has no timeout-minutes", name)
		}
	}
}

func TestCIMacOSOnlyOnPush(t *testing.T) {
	w, _ := loadCI(t)
	for name, job := range w.Jobs {
		if !strings.Contains(job.RunsOn, "macos") {
			continue
		}
		if !strings.Contains(job.If, "github.event_name == 'push'") {
			t.Errorf("macOS job %s runs on pull requests: if = %q", name, job.If)
		}
	}
	if !strings.Contains(w.Jobs["test"].RunsOn, "ubuntu") {
		t.Errorf("test runs-on = %q, want ubuntu", w.Jobs["test"].RunsOn)
	}
}

func TestCIGateNeedsEveryJob(t *testing.T) {
	w, _ := loadCI(t)
	gate, ok := w.Jobs["ci"]
	if !ok {
		t.Fatal("no ci gate job")
	}
	if !strings.Contains(gate.If, "always()") {
		t.Errorf("ci gate if = %q, want always()", gate.If)
	}
	for name := range w.Jobs {
		if name != "ci" && !slices.Contains(gate.Needs, name) {
			t.Errorf("ci gate does not need %s", name)
		}
	}
}

func TestCIActionsPinned(t *testing.T) {
	_, raw := loadCI(t)
	pinned := regexp.MustCompile(`uses: [\w.-]+/[\w./-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	for line := range strings.SplitSeq(raw, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))
		if strings.HasPrefix(line, "uses:") && !pinned.MatchString(line) {
			t.Errorf("action not pinned to a SHA with version comment: %s", line)
		}
	}
}

func TestCIGolangciLintMatchesToolVersions(t *testing.T) {
	var want string
	for line := range strings.SplitSeq(readFile(t, ".tool-versions"), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == "golangci-lint" {
			want = "v" + f[1]
		}
	}
	w, _ := loadCI(t)
	found := false
	for _, s := range w.Jobs["lint"].Steps {
		if strings.HasPrefix(s.Uses, "golangci/golangci-lint-action@") {
			found = true
			if s.With["version"] != want {
				t.Errorf("golangci-lint version = %q, want %q", s.With["version"], want)
			}
		}
	}
	if !found {
		t.Error("lint job has no golangci-lint-action step")
	}
}

type dependabotUpdate struct {
	Ecosystem string `yaml:"package-ecosystem"`
}

func TestDependabotCoversActions(t *testing.T) {
	var cfg struct {
		Updates []dependabotUpdate `yaml:"updates"`
	}
	if err := yaml.Unmarshal([]byte(readFile(t, proposalDir+"/dependabot.yml")), &cfg); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(cfg.Updates, func(u dependabotUpdate) bool {
		return u.Ecosystem == "github-actions"
	}) {
		t.Error("dependabot.yml has no github-actions update")
	}
}
