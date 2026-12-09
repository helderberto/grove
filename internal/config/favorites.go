package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func FavoritesPath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "favorites")
}

func ReadFavorites(path string) ([]string, error) {
	body, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for line := range strings.SplitSeq(string(body), "\n") {
		if id := strings.TrimSpace(line); id != "" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func WriteFavorites(path string, ids []string) error {
	sorted := slices.Sorted(slices.Values(ids))
	var body strings.Builder
	for _, id := range sorted {
		body.WriteString(id + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body.String()), 0o644)
}
