package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"
)

type ChooserOptions struct {
	Themes  []Theme
	Current string
	Keymap  string
	Theme   Theme
	Height  int
}

type themeMatch struct {
	theme Theme
	idx   []int
}

type themeNames []Theme

func (n themeNames) Len() int            { return len(n) }
func (n themeNames) String(i int) string { return n[i].Name }

type Chooser struct {
	themes    []Theme
	shown     []themeMatch
	input     textinput.Model
	keys      keyMap
	vimKeys   vimKeyMap
	vim       bool
	filtering bool
	cursor    int
	offset    int
	width     int
	height    int
	inlineH   int
	current   string
	theme     Theme
	done      bool
	chosen    bool
}

func NewChooser(opts ChooserOptions) Chooser {
	theme := opts.Theme
	if theme.Name == "" {
		theme = Branch
	}
	in := textinput.New()
	in.Prompt = "> "
	in.PromptStyle = in.PromptStyle.Foreground(theme.Accent)
	in.TextStyle = in.TextStyle.Foreground(theme.Text)
	in.Focus()
	c := Chooser{themes: opts.Themes, input: in, keys: newKeyMap(), current: opts.Current, theme: theme, inlineH: opts.Height}
	if opts.Keymap == "vim" {
		c.vim, c.vimKeys = true, newVimKeyMap()
		c.input.Blur()
	}
	c.refilter()
	for i, m := range c.shown {
		if m.theme.Name == opts.Current {
			c.cursor = i
		}
	}
	return c
}

func (c Chooser) Chosen() (string, bool) {
	if !c.chosen {
		return "", false
	}
	return c.shown[c.cursor].theme.Name, true
}

func (c Chooser) Init() tea.Cmd { return textinput.Blink }

func (c Chooser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width, c.height = msg.Width, msg.Height
		if c.inlineH > 0 {
			c.height = min(msg.Height, c.inlineH)
		}
		c.scroll()
		return c, nil
	case tea.KeyMsg:
		if c.vim && !c.filtering {
			return c.handleNormalKey(msg)
		}
		return c.handleKey(msg)
	}
	return c, nil
}

func (c Chooser) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := c.vimKeys
	switch {
	case key.Matches(msg, k.Quit):
		return c.quit()
	case key.Matches(msg, k.Up):
		c.move(-1)
	case key.Matches(msg, k.Down):
		c.move(1)
	case key.Matches(msg, k.Filter):
		c.filtering = true
		return c, c.input.Focus()
	case key.Matches(msg, c.keys.Resume):
		return c.choose()
	}
	return c, nil
}

func (c Chooser) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case c.vim && key.Matches(msg, c.vimKeys.Normal):
		c.filtering = false
		c.input.Blur()
		return c, nil
	case key.Matches(msg, c.keys.Quit):
		return c.quit()
	case key.Matches(msg, c.keys.Resume):
		return c.choose()
	case key.Matches(msg, c.keys.Up):
		c.move(-1)
		return c, nil
	case key.Matches(msg, c.keys.Down):
		c.move(1)
		return c, nil
	}
	before := c.input.Value()
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	if c.input.Value() != before {
		c.refilter()
	}
	return c, cmd
}

func (c Chooser) quit() (tea.Model, tea.Cmd) {
	c.done = true
	return c, tea.Quit
}

func (c Chooser) choose() (tea.Model, tea.Cmd) {
	if len(c.shown) == 0 {
		return c, nil
	}
	c.done, c.chosen = true, true
	return c, tea.Quit
}

func (c *Chooser) refilter() {
	c.shown = c.shown[:0]
	if q := strings.ToLower(c.input.Value()); q == VariantDark || q == VariantLight {
		for _, t := range c.themes {
			if t.Variant == q {
				c.shown = append(c.shown, themeMatch{theme: t})
			}
		}
	} else if q != "" {
		for _, m := range fuzzy.FindFrom(q, themeNames(c.themes)) {
			c.shown = append(c.shown, themeMatch{theme: c.themes[m.Index], idx: runeIndexes(c.themes[m.Index].Name, m.MatchedIndexes)})
		}
	} else {
		for _, t := range c.themes {
			c.shown = append(c.shown, themeMatch{theme: t})
		}
	}
	c.cursor, c.offset = 0, 0
}

func (c *Chooser) move(delta int) {
	c.cursor = min(max(c.cursor+delta, 0), max(len(c.shown)-1, 0))
	c.scroll()
}

func (c *Chooser) scroll() {
	h := max(c.listHeight(), 1)
	c.offset = min(max(c.offset, c.cursor-h+1), c.cursor)
}
