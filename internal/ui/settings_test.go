package ui

import (
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	comma = typed(",")
	down  = tea.KeyMsg{Type: tea.KeyDown}
	up    = tea.KeyMsg{Type: tea.KeyUp}
	tab   = tea.KeyMsg{Type: tea.KeyTab}
	space = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
)

func TestSettingsOpen(t *testing.T) {
	cases := []struct {
		name     string
		keymap   string
		msgs     []tea.Msg
		wantOpen bool
		wantQ    string
	}{
		{"comma opens", "", []tea.Msg{comma}, true, ""},
		{"typed into non-empty query", "", []tea.Msg{typed("a"), comma}, false, "a,"},
		{"vim normal opens", "vim", []tea.Msg{comma}, true, ""},
		{"vim filter types it", "vim", []tea.Msg{typed("/"), comma}, false, ","},
		{"not from help", "", []tea.Msg{questionMark, comma}, false, ""},
		{"esc closes", "", []tea.Msg{comma, esc}, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, cmd := press(newModel(Options{Keymap: c.keymap}), c.msgs...)
			assert.Equal(t, c.wantOpen, m.settings.open)
			assert.Equal(t, c.wantQ, m.input.Value())
			assert.False(t, isQuit(cmd), "must not quit")
		})
	}
}

func TestSettingsPreviewsThemes(t *testing.T) {
	themes := Themes()
	cases := []struct {
		name string
		msgs []tea.Msg
		want Theme
	}{
		{"opening keeps theme", []tea.Msg{comma}, themes[0]},
		{"down previews next", []tea.Msg{comma, down}, themes[1]},
		{"j previews next", []tea.Msg{comma, typed("j"), typed("j")}, themes[2]},
		{"up clamps", []tea.Msg{comma, up}, themes[0]},
		{"bottom clamps", []tea.Msg{comma, tea.KeyMsg{Type: tea.KeyEnd}}, themes[len(themes)-1]},
		{"esc restores", []tea.Msg{comma, down, down, esc}, themes[0]},
		{"other fields keep preview", []tea.Msg{comma, down, tab, down}, themes[1]},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(newModel(Options{}), c.msgs...)
			assert.Equal(t, c.want.Name, m.theme.Name)
		})
	}
}

func TestSettingsStartsAtCurrentTheme(t *testing.T) {
	m, _ := press(newModel(Options{Theme: nordTheme(t)}), comma, down)
	themes := Themes()
	i := slices.IndexFunc(themes, func(th Theme) bool { return th.Name == "nord" })
	require.NotEqual(t, -1, i, "nord missing from Themes()")
	require.Less(t, i+1, len(themes), "nord is the last theme")
	assert.Equal(t, themes[i+1].Name, m.theme.Name)
}

func TestSettingsSwallowsKeys(t *testing.T) {
	m, cmd := press(newModel(Options{}), comma, tea.KeyMsg{Type: tea.KeyCtrlA}, typed("x"), questionMark)
	assert.False(t, m.showGone)
	assert.False(t, m.helpOpen)
	assert.Empty(t, m.input.Value())
	assert.Equal(t, 0, m.cursor)
	assert.False(t, isQuit(cmd))
	_, cmd = press(m, tea.KeyMsg{Type: tea.KeyCtrlC})
	assert.True(t, isQuit(cmd), "ctrl+c should quit")
}

func TestSettingsApplyEmitsSave(t *testing.T) {
	var got *Settings
	save := func(s Settings) error {
		got = &s
		return nil
	}
	m, cmd := press(newModel(Options{Save: save}), comma, down, tab, down, tab, space, enter)
	require.Nil(t, got, "save must run in the command")
	require.False(t, m.settings.open)
	require.Nil(t, m.Chosen())
	require.NotNil(t, cmd)
	msg, ok := cmd().(settingsSavedMsg)
	assert.True(t, ok)
	require.NoError(t, msg.err)
	want := Settings{Theme: Themes()[1].Name, Keymap: "vim", ShowGone: true}
	require.NotNil(t, got)
	assert.Equal(t, want, *got)
	assert.True(t, m.vim)
	assert.True(t, m.showGone)
	assert.Len(t, m.items, 3)
	assert.Equal(t, want.Theme, m.theme.Name)
	m, _ = press(m, typed("j"))
	assert.Equal(t, 1, m.cursor, "vim keys not live")
}

func TestSettingsApplyBackToDefaultKeymap(t *testing.T) {
	m, _ := press(newModel(Options{Keymap: "vim"}), comma, tab, typed("l"), enter, typed("j"))
	assert.False(t, m.vim)
	assert.Equal(t, "j", m.input.Value())
}

func TestSettingsApplyWithoutSaver(t *testing.T) {
	m, cmd := press(newModel(Options{}), comma, down, enter)
	assert.Nil(t, cmd)
	assert.Equal(t, Themes()[1].Name, m.theme.Name)
}
