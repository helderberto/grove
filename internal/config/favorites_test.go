package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFavoritesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "favorites")
	if err := WriteFavorites(path, []string{"b", "a"}); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(path)
	if string(body) != "a\nb\n" {
		t.Errorf("file %q", body)
	}
	got, err := ReadFavorites(path)
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("got %v %v", got, err)
	}
}

func TestReadFavorites(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, body string
		want       []string
	}{
		{"skips blank lines and spaces", "a\n\n  b  \n", []string{"a", "b"}},
		{"empty file", "", nil},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.name)
		if err := os.WriteFile(path, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := ReadFavorites(path)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v %v", c.name, got, err)
		}
	}
}

func TestReadFavoritesMissingFile(t *testing.T) {
	got, err := ReadFavorites(filepath.Join(t.TempDir(), "none"))
	if err != nil || got != nil {
		t.Errorf("got %v %v", got, err)
	}
}

func TestFavoritesPath(t *testing.T) {
	if got := FavoritesPath("/c/grove/config.toml"); got != "/c/grove/favorites" {
		t.Errorf("got %q", got)
	}
}
