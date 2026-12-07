package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
			if m.settings.open != c.wantOpen {
				t.Errorf("open %v", m.settings.open)
			}
			if q := m.input.Value(); q != c.wantQ {
				t.Errorf("query %q", q)
			}
			if isQuit(cmd) {
				t.Error("must not quit")
			}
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
			if m.theme.Name != c.want.Name {
				t.Errorf("theme %q want %q", m.theme.Name, c.want.Name)
			}
		})
	}
}

func TestSettingsStartsAtCurrentTheme(t *testing.T) {
	m, _ := press(newModel(Options{Theme: nord}), comma, down)
	themes := Themes()
	for i, th := range themes {
		if th.Name == "nord" && m.theme.Name != themes[i+1].Name {
			t.Errorf("theme %q", m.theme.Name)
		}
	}
}

func TestSettingsSwallowsKeys(t *testing.T) {
	m, cmd := press(newModel(Options{}), comma, tea.KeyMsg{Type: tea.KeyCtrlA}, typed("x"), questionMark)
	if m.showGone || m.helpOpen || m.input.Value() != "" || m.cursor != 0 || isQuit(cmd) {
		t.Errorf("showGone %v help %v query %q", m.showGone, m.helpOpen, m.input.Value())
	}
	if _, cmd := press(m, tea.KeyMsg{Type: tea.KeyCtrlC}); !isQuit(cmd) {
		t.Error("ctrl+c should quit")
	}
}

func TestSettingsApplyEmitsSave(t *testing.T) {
	var got *Settings
	save := func(s Settings) error {
		got = &s
		return nil
	}
	m, cmd := press(newModel(Options{Save: save}), comma, down, tab, down, tab, space, enter)
	if got != nil {
		t.Fatal("save must run in the command")
	}
	if m.settings.open || m.Chosen() != nil || cmd == nil {
		t.Fatalf("open %v chosen %v", m.settings.open, m.Chosen())
	}
	if msg, ok := cmd().(settingsSavedMsg); !ok || msg.err != nil {
		t.Errorf("msg %+v", msg)
	}
	want := Settings{Theme: Themes()[1].Name, Keymap: "vim", ShowGone: true}
	if got == nil || *got != want {
		t.Errorf("saved %+v want %+v", got, want)
	}
	if !m.vim || !m.showGone || len(m.items) != 3 || m.theme.Name != want.Theme {
		t.Errorf("vim %v showGone %v items %d theme %q", m.vim, m.showGone, len(m.items), m.theme.Name)
	}
	if m, _ = press(m, typed("j")); m.cursor != 1 {
		t.Errorf("vim keys not live: cursor %d", m.cursor)
	}
}

func TestSettingsApplyBackToDefaultKeymap(t *testing.T) {
	m, _ := press(newModel(Options{Keymap: "vim"}), comma, tab, typed("l"), enter, typed("j"))
	if m.vim || m.input.Value() != "j" {
		t.Errorf("vim %v query %q", m.vim, m.input.Value())
	}
}

func TestSettingsApplyWithoutSaver(t *testing.T) {
	m, cmd := press(newModel(Options{}), comma, down, enter)
	if cmd != nil || m.theme.Name != Themes()[1].Name {
		t.Errorf("cmd %v theme %q", cmd != nil, m.theme.Name)
	}
}
