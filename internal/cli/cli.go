package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

type PickOptions struct {
	ShowGone, Inline, Icons bool
	GroupByRepo             bool
	Height                  int
	Keymap                  string
	Theme                   ui.Theme
	Auto                    func() ui.Theme
}

const (
	defaultHeight = 15
	minHeight     = 7
)

type Env struct {
	Stdout, Stderr  io.Writer
	Agents          []agent.Agent
	Version         string
	Getenv          func(key string) string
	Getwd           func() (string, error)
	Pick            func(list []session.Session, opts PickOptions) (*session.Session, error)
	Resume          func(cmd []string, cwd string) error
	Worktrees       git.Lister
	Dash            func(trees []git.Tree, opts PickOptions) (DashResult, error)
	ConfigPath      string
	IsTerminal      func() bool
	StdinIsTerminal func() bool
	DarkBackground  func() bool
	ChooseTheme     func(opts ui.ChooserOptions) (string, bool, error)
	EditSettings    func(cur ui.Settings, opts ui.SettingsOptions) (ui.Settings, bool, error)
	MCP             func(ctx context.Context) error
}

const usage = `Usage:
  grove [--all] [--icons] [--theme NAME]
                           open the session picker
  grove --here             only sessions of the repo in the current directory
  grove --inline [--height N]
                           open the picker under the prompt, N lines tall
  grove dash [--all]       open the lazygit-style dashboard
  grove ls [--all]         print sessions as tab-separated rows
  grove config path        print the settings file path
  grove config init        write a default settings file
  grove themes             pick the default color theme (or "auto"), or list them when piped
  grove themes NAME        set the default color theme
  grove settings           edit settings, or print them when piped
  grove mcp                serve sessions to AI apps over MCP; grove mcp --help to connect
  grove --version

Flags:
`

func Run(ctx context.Context, args []string, env Env) int {
	if len(args) > 1 && args[0] == "mcp" && isHelpFlag(args[1]) {
		fmt.Fprint(env.Stdout, mcpSetup)
		return 0
	}
	var all, icons, version, inline, inRepo bool
	var height int
	fs := flag.NewFlagSet("grove", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() {
		fmt.Fprint(env.Stderr, usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&all, "all", false, "include sessions whose directory is gone")
	fs.BoolVar(&icons, "icons", false, "show Nerd Font icons (also GROVE_ICONS=1)")
	fs.BoolVar(&version, "version", false, "print version")
	fs.BoolVar(&inline, "inline", false, "draw the picker under the prompt instead of full screen")
	fs.IntVar(&height, "height", defaultHeight, "inline picker height in lines, implies --inline")
	fs.String("theme", "", "color theme, see grove themes")
	fs.BoolVar(&inRepo, "here", false, "only sessions of the repo in the current directory, all its worktrees included")

	cmd, err := parse(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if height < minHeight {
		fmt.Fprintf(env.Stderr, "grove: --height must be at least %d\n", minHeight)
		return 2
	}
	if version {
		fmt.Fprintf(env.Stdout, "grove %s\n", env.Version)
		return 0
	}
	if cmd == "config" {
		return runConfig(fs.Arg(0), env)
	}
	if cmd == "themes" {
		return runThemes(cmdArgs{rest: fs.Args(), height: height}, env)
	}
	if cmd == "settings" {
		return runSettings(cmdArgs{rest: fs.Args(), height: height}, env)
	}
	if cmd == "mcp" {
		return runMCP(ctx, env)
	}
	if cmd != "" && cmd != "ls" && cmd != "dash" {
		fmt.Fprintf(env.Stderr, "unknown command %q\n", cmd)
		fs.Usage()
		return 2
	}
	s, err := loadSettings(fs, env)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 2
	}
	list, err := collect(env.Agents)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if inRepo {
		cwd, err := env.Getwd()
		if err != nil {
			fmt.Fprintln(env.Stderr, "grove:", err)
			return 1
		}
		list = here(ctx, list, hereEnv{cwd: cwd, worktrees: env.Worktrees})
	}
	if cmd == "ls" {
		writeLs(env.Stdout, filterGone(list, s.showGone))
		return 0
	}
	opts := PickOptions{ShowGone: s.showGone, GroupByRepo: s.groupByRepo, Keymap: s.keymap, Theme: s.theme, Auto: s.auto, Icons: icons || env.Getenv("GROVE_ICONS") == "1", Inline: inline || isSet(fs, "height"), Height: height}
	if cmd == "dash" {
		return dash(ctx, list, opts, env)
	}
	return pick(list, opts, env)
}

func parse(fs *flag.FlagSet, args []string) (string, error) {
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	cmd := fs.Arg(0)
	if cmd == "" {
		return "", nil
	}
	return cmd, fs.Parse(fs.Args()[1:])
}

func collect(agents []agent.Agent) ([]session.Session, error) {
	var all []session.Session
	for _, a := range agents {
		list, err := a.Sessions()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name(), err)
		}
		all = append(all, list...)
	}
	session.SortByRecent(all)
	return all, nil
}

func filterGone(list []session.Session, all bool) []session.Session {
	if all {
		return list
	}
	var out []session.Session
	for _, s := range list {
		if s.Status != session.StatusGone {
			out = append(out, s)
		}
	}
	return out
}

func isSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

func pick(list []session.Session, opts PickOptions, env Env) int {
	chosen, err := env.Pick(list, opts)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if chosen == nil {
		return 0
	}
	return resume(*chosen, env)
}

func isHelpFlag(arg string) bool {
	return arg == "-h" || arg == "--help" || arg == "-help"
}
