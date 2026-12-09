package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "config.toml")
	if err := Init(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Errorf("written file loads as %+v %v", got, err)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), "#") || !strings.Contains(string(body), "group_by_repo = false") {
		t.Errorf("file not commented: %q", body)
	}
	if err := Init(path); err == nil || !strings.Contains(err.Error(), "exists") {
		t.Errorf("second init: %v", err)
	}
}
