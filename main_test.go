package main

import (
	"reflect"
	"runtime/debug"
	"testing"
)

func TestDefaultAgents(t *testing.T) {
	agents, err := defaultAgents()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range agents {
		names = append(names, a.Name())
	}
	if want := []string{"claude", "gemini"}; !reflect.DeepEqual(names, want) {
		t.Errorf("got %v", names)
	}
}

func TestVersionFrom(t *testing.T) {
	built := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}
	devel := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}
	cases := []struct {
		v    string
		info *debug.BuildInfo
		want string
	}{
		{"1.0.0", built, "1.0.0"},
		{"dev", built, "v0.1.0"},
		{"dev", devel, "dev"},
		{"dev", nil, "dev"},
	}
	for _, c := range cases {
		if got := versionFrom(c.v, c.info); got != c.want {
			t.Errorf("%v: got %q want %q", c, got, c.want)
		}
	}
}
