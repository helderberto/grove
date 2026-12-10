package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type job struct {
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
}

func DefaultJobsRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "jobs"), nil
}

func (c *Claude) WithJobs(root string) *Claude {
	c.jobsRoot = root
	return c
}

func loadRuns(root string) map[string]string {
	out := map[string]string{}
	if root == "" {
		return out
	}
	files, _ := filepath.Glob(filepath.Join(root, "*", "state.json"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		var j job
		if err != nil || json.Unmarshal(data, &j) != nil || j.SessionID == "" {
			continue
		}
		out[j.SessionID] = "background"
		if j.State != "" {
			out[j.SessionID] += ", " + j.State
		}
	}
	return out
}
