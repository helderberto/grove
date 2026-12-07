package ui

import "testing"

func TestLayoutFor(t *testing.T) {
	tests := []struct {
		width, height int
		want          mode
	}{
		{100, 40, horizontal},
		{100, 19, horizontal},
		{120, 10, horizontal},
		{99, 40, vertical},
		{99, 20, vertical},
		{99, 19, listOnly},
		{80, 15, listOnly},
		{60, 20, vertical},
	}
	for _, tt := range tests {
		if got := layoutFor(tt.width, tt.height); got != tt.want {
			t.Errorf("layoutFor(%d, %d) = %v, want %v", tt.width, tt.height, got, tt.want)
		}
	}
}

func TestLayoutSizes(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		want          layout
	}{
		{"horizontal", 120, 40, layout{mode: horizontal, contentW: 104, listW: 41, listH: 32, previewW: 60, previewH: 32}},
		{"vertical", 80, 40, layout{mode: vertical, contentW: 68, listW: 68, listH: 16, previewW: 68, previewH: 15}},
		{"list only", 80, 15, layout{mode: listOnly, contentW: 68, listW: 68, listH: 9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Model{width: tt.width, height: tt.height}).layout(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
