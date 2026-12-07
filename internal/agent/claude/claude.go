package claude

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/helderberto/grove/internal/session"
)

const name = "claude"

type Claude struct {
	root string
}

func New(projectsRoot string) *Claude {
	return &Claude{root: projectsRoot}
}

func DefaultRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "projects"), nil
}

func (c *Claude) Name() string { return name }

func (c *Claude) ResumeCmd(s session.Session) []string {
	return []string{name, "--resume", s.ID}
}

func (c *Claude) Sessions() ([]session.Session, error) {
	files, err := filepath.Glob(filepath.Join(c.root, "*", "*.jsonl"))
	if err != nil {
		return nil, err
	}
	var (
		mu  sync.Mutex
		out []session.Session
		wg  sync.WaitGroup
	)
	jobs := make(chan string)
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				if s, ok := parseFile(path); ok {
					mu.Lock()
					out = append(out, s)
					mu.Unlock()
				}
			}
		}()
	}
	for _, f := range files {
		jobs <- f
	}
	close(jobs)
	wg.Wait()
	session.SortByRecent(out)
	return out, nil
}
