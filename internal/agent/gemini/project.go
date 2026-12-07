package gemini

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type roots struct {
	tmp    string
	bySlug map[string]string
}

func projectRoots(root string) roots {
	r := roots{tmp: filepath.Join(root, "tmp"), bySlug: map[string]string{}}
	data, err := os.ReadFile(filepath.Join(root, "projects.json"))
	if err != nil {
		return r
	}
	var registry struct {
		Projects map[string]string `json:"projects"`
	}
	if json.Unmarshal(data, &registry) != nil {
		return r
	}
	for path, slug := range registry.Projects {
		r.bySlug[slug] = path
	}
	return r
}

func (r roots) cwd(slug string) string {
	data, err := os.ReadFile(filepath.Join(r.tmp, slug, ".project_root"))
	if err == nil {
		if cwd := strings.TrimSpace(string(data)); cwd != "" {
			return cwd
		}
	}
	return r.bySlug[slug]
}
