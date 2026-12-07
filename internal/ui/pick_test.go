package ui

import (
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPickReturnsChosen(t *testing.T) {
	got, err := Pick(New(sample(), Options{}), tea.WithInput(strings.NewReader("\r")), tea.WithOutput(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != "id-1" {
		t.Errorf("got %+v", got)
	}
}

func TestRunDashReturnsChosen(t *testing.T) {
	got, err := RunDash(NewDash(sampleTrees(), DashOptions{}), tea.WithInput(strings.NewReader("2\r")), tea.WithOutput(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if got.Chosen() == nil || got.Chosen().ID != "id-1" {
		t.Errorf("got %+v", got.Chosen())
	}
}

func TestPickEscReturnsNil(t *testing.T) {
	got, err := Pick(New(sample(), Options{}), tea.WithInput(strings.NewReader("\x1b")), tea.WithOutput(io.Discard))
	if err != nil || got != nil {
		t.Errorf("got %+v %v", got, err)
	}
}
