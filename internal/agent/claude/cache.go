package claude

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

type entry struct {
	Size    int64            `json:"size"`
	ModTime int64            `json:"mtime"`
	Session *session.Session `json:"session,omitempty"`
}

type entries map[string]entry

const cacheVersion = 2

type cacheFile struct {
	Version int     `json:"version"`
	Entries entries `json:"entries"`
}

func DefaultCachePath() (string, error) {
	dir := os.Getenv("XDG_CACHE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".cache")
	}
	return filepath.Join(dir, "grove", "sessions.json"), nil
}

func entryFor(info os.FileInfo) entry {
	return entry{Size: info.Size(), ModTime: info.ModTime().UnixNano()}
}

func (e entry) matches(other entry) bool {
	return e.Size == other.Size && e.ModTime == other.ModTime
}

func loadCache(path string) entries {
	out := entries{}
	if path == "" {
		return out
	}
	data, err := os.ReadFile(path)
	var f cacheFile
	if err != nil || json.Unmarshal(data, &f) != nil || f.Version != cacheVersion || f.Entries == nil {
		return out
	}
	return f.Entries
}

func saveCache(path string, e entries) {
	data, err := json.Marshal(cacheFile{Version: cacheVersion, Entries: e})
	if err != nil {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, "sessions-*.json")
	if err != nil {
		return
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		_ = os.Remove(tmp.Name())
	}
}
