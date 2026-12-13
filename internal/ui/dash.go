package ui

import (
	"os/exec"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
)

type panelID int

const (
	treesPanel panelID = iota
	sessionsPanel
	panelCount
)

type DashOptions struct {
	Icons  bool
	Now    func() time.Time
	Theme  Theme
	Status func(dir string) (git.Status, error)
	Remove func(git.Tree) error
	Dirty  func(path string) bool
	Diff   func(dir string) *exec.Cmd
}

type Dash struct {
	trees         []git.Tree
	focus         panelID
	tree, sess    int
	width, height int
	icons         Icons
	now           func() time.Time
	chosen        *session.Session
	search        bool
	quitting      bool
	theme         Theme
	confirm       *confirmRemove
	remove        func(git.Tree) error
	dirty         func(path string) bool
	diff          func(dir string) *exec.Cmd
	readStatus    func(dir string) (git.Status, error)
	git           statusMsg
}

func NewDash(trees []git.Tree, opts DashOptions) Dash {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	theme := opts.Theme
	if theme.Name == "" {
		theme = Branch
	}
	return Dash{trees: trees, icons: IconSet(opts.Icons), now: now, theme: theme, remove: opts.Remove, dirty: opts.Dirty, diff: opts.Diff, readStatus: opts.Status}
}

func (d Dash) Chosen() *session.Session { return d.chosen }

func (d Dash) Search() bool { return d.search }

func (d Dash) Init() tea.Cmd { return d.loadStatus() }

func (d Dash) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		d.width, d.height = msg.Width, msg.Height
	case removedMsg:
		return d.removed(msg), nil
	case tea.KeyMsg:
		if d.confirm != nil {
			return d.handleConfirmKey(msg.String())
		}
		return d.handleKey(msg.String())
	case statusMsg:
		d.receiveStatus(msg)
	}
	return d, nil
}

func (d Dash) handleKey(k string) (Dash, tea.Cmd) {
	switch k {
	case "q", "esc", "ctrl+c":
		d.quitting = true
		return d, tea.Quit
	case "/":
		d.search, d.quitting = true, true
		return d, tea.Quit
	case "1":
		d.focus = treesPanel
	case "2":
		d.focus = sessionsPanel
	case "tab":
		d.focus = (d.focus + 1) % panelCount
	case "shift+tab":
		d.focus = (d.focus + panelCount - 1) % panelCount
	case "j", "down":
		return d, d.move(1)
	case "k", "up":
		return d, d.move(-1)
	case "enter":
		return d.enter()
	case "d":
		return d.openRemove(), nil
	case "v":
		return d, d.openDiff()
	}
	return d, nil
}

func (d Dash) enter() (Dash, tea.Cmd) {
	if d.focus == treesPanel {
		d.focus = sessionsPanel
		return d, nil
	}
	s, ok := d.selected()
	if !ok {
		return d, nil
	}
	d.chosen, d.quitting = &s, true
	return d, tea.Quit
}

func (d *Dash) move(delta int) tea.Cmd {
	if d.focus == treesPanel {
		before := d.tree
		d.tree = clamp(d.tree+delta, len(d.trees))
		if d.tree != before {
			d.sess = 0
			return d.loadStatus()
		}
		return nil
	}
	d.sess = clamp(d.sess+delta, len(d.sessions()))
	return nil
}

func clamp(i, n int) int {
	return max(min(i, n-1), 0)
}

func (d Dash) sessions() []session.Session {
	if len(d.trees) == 0 {
		return nil
	}
	return d.trees[d.tree].Sessions
}

func (d Dash) selected() (session.Session, bool) {
	list := d.sessions()
	if len(list) == 0 {
		return session.Session{}, false
	}
	return list[d.sess], true
}
