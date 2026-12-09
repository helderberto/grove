package ui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/session"
)

type Options struct {
	ShowGone    bool
	GroupByRepo bool
	Icons       bool
	Inline      bool
	Keymap      string
	Height      int
	Theme       Theme
	Now         func() time.Time
	Save        func(Settings) error
	Auto        func() Theme

	Favorites     []string
	SaveFavorites func([]string) error
}

type Model struct {
	sessions  []session.Session
	visible   []session.Session
	items     []Item
	input     textinput.Model
	preview   viewport.Model
	keys      keyMap
	vimKeys   vimKeyMap
	vim       bool
	filtering bool
	pendingG  bool
	showGone  bool
	group     bool
	cursor    int
	offset    int
	width     int
	height    int
	chosen    *session.Session
	now       func() time.Time
	icons     Icons
	inline    bool
	inlineH   int
	quitting  bool
	helpOpen  bool
	theme     Theme
	settings  settingsState
	save      func(Settings) error
	notice    string
	auto      func() Theme

	favorites     map[string]bool
	saveFavorites func([]string) error
}

func New(list []session.Session, opts Options) Model {
	theme := opts.Theme
	if theme.Name == "" {
		theme = Branch
	}
	in := textinput.New()
	in.Prompt = "> "
	in.PromptStyle = in.PromptStyle.Foreground(theme.Accent)
	in.TextStyle = in.TextStyle.Foreground(theme.Text)
	in.Focus()
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	m := Model{sessions: list, input: in, keys: newKeyMap(), showGone: opts.ShowGone, group: opts.GroupByRepo, now: now, inline: opts.Inline, inlineH: opts.Height, icons: IconSet(opts.Icons), theme: theme, save: opts.Save, auto: opts.Auto}
	m.favorites, m.saveFavorites = favoriteSet(opts.Favorites), opts.SaveFavorites
	if opts.Keymap == "vim" {
		m.vim, m.vimKeys = true, newVimKeyMap()
		m.input.Blur()
	}
	m.refilter()
	return m
}

func (m Model) Chosen() *session.Session { return m.chosen }

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.inline {
			m.height = min(msg.Height, m.inlineH)
		}
		m.scroll()
		m.syncPreview()
		return m, nil
	case settingsSavedMsg:
		if msg.err != nil {
			m.notice = "settings not saved: " + msg.err.Error()
		}
		return m, nil
	case favoritesSavedMsg:
		if msg.err != nil {
			m.notice = "favorites not saved: " + msg.err.Error()
		}
		return m, nil
	case tea.KeyMsg:
		m.notice = ""
		handle := m.handleKey
		if m.vim {
			handle = m.handleVimKey
		}
		if m.settings.open {
			handle = m.handleSettingsKey
		}
		if next, cmd, handled := handle(msg); handled {
			return next, cmd
		}
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.refilter()
	}
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	if m.helpOpen {
		return m.handleHelpKey(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Help) && m.input.Value() == "":
		m.helpOpen = true
		return m, nil, true
	case key.Matches(msg, m.keys.Settings) && m.input.Value() == "":
		m.openSettings()
		return m, nil, true
	case key.Matches(msg, m.keys.Quit):
		m.quitting = true
		return m, tea.Quit, true
	case key.Matches(msg, m.keys.Resume):
		if len(m.items) == 0 || m.items[m.cursor].Header {
			return m, nil, true
		}
		c := m.items[m.cursor].Session
		m.chosen = &c
		m.quitting = true
		return m, tea.Quit, true
	case key.Matches(msg, m.keys.Up):
		m.move(-1)
		return m, nil, true
	case key.Matches(msg, m.keys.Down):
		m.move(1)
		return m, nil, true
	case key.Matches(msg, m.keys.ToggleFavorite):
		return m.toggleFavorite()
	case key.Matches(msg, m.keys.ToggleGone):
		m.showGone = !m.showGone
		m.refilter()
		return m, nil, true
	case key.Matches(msg, m.keys.ToggleGroup):
		return m.toggleGroup()
	case key.Matches(msg, m.keys.ScrollDown):
		m.preview.HalfPageDown()
		return m, nil, true
	case key.Matches(msg, m.keys.ScrollUp):
		m.preview.HalfPageUp()
		return m, nil, true
	}
	return m, nil, false
}

func (m *Model) refilter() {
	m.visible = m.visible[:0:0]
	for _, s := range m.sessions {
		if m.showGone || s.Status != session.StatusGone {
			m.visible = append(m.visible, s)
		}
	}
	m.items = m.arrange(Filter(m.favoritesFirst(m.visible), FilterOptions{Query: m.input.Value(), Now: m.now()}))
	m.cursor, m.offset = m.seek(0, 1), 0
	m.resetPreview()
}
