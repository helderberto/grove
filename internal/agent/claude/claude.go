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
	root      string
	cachePath string
	parse     func(path string) (session.Session, bool)
	jobsRoot  string
}

func New(projectsRoot string) *Claude {
	return &Claude{root: projectsRoot, parse: parseFile}
}

func (c *Claude) WithCache(path string) *Claude {
	c.cachePath = path
	return c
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
	cached := loadCache(c.cachePath)
	fresh := make(entries, len(files))
	var stale []string
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		e := entryFor(info)
		if old, ok := cached[f]; ok && old.matches(e) {
			fresh[f] = old
			continue
		}
		fresh[f] = e
		stale = append(stale, f)
	}
	for path, s := range c.parseAll(stale) {
		e := fresh[path]
		e.Session = &s
		fresh[path] = e
	}
	if c.cachePath != "" && (len(stale) > 0 || len(fresh) != len(cached)) {
		saveCache(c.cachePath, fresh)
	}
	runs := loadRuns(c.jobsRoot)
	resolver := session.NewResolver()
	var out []session.Session
	for _, e := range fresh {
		if e.Session != nil {
			s := resolver.New(*e.Session)
			s.Run = runs[s.ID]
			out = append(out, s)
		}
	}
	session.SortByRecent(out)
	return out, nil
}

func (c *Claude) parseAll(paths []string) map[string]session.Session {
	var (
		mu  sync.Mutex
		out = map[string]session.Session{}
		wg  sync.WaitGroup
	)
	jobs := make(chan string)
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Go(func() {
			for path := range jobs {
				if s, ok := c.parse(path); ok {
					mu.Lock()
					out[path] = s
					mu.Unlock()
				}
			}
		})
	}
	for _, p := range paths {
		jobs <- p
	}
	close(jobs)
	wg.Wait()
	return out
}
