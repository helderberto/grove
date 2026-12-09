package ui

import (
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPickReturnsChosen(t *testing.T) {
	got, err := Pick(New(sample(), Options{}), tea.WithInput(strings.NewReader("\r")), tea.WithOutput(io.Discard))
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "id-1", got.ID)
}

func TestRunDashReturnsChosen(t *testing.T) {
	got, err := RunDash(NewDash(sampleTrees(), DashOptions{}), tea.WithInput(strings.NewReader("2\r")), tea.WithOutput(io.Discard))
	require.NoError(t, err)
	require.NotNil(t, got.Chosen())
	assert.Equal(t, "id-1", got.Chosen().ID)
}

func TestPickEscReturnsNil(t *testing.T) {
	got, err := Pick(New(sample(), Options{}), tea.WithInput(strings.NewReader("\x1b")), tea.WithOutput(io.Discard))
	require.NoError(t, err)
	assert.Nil(t, got)
}
