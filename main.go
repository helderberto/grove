package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/agent/claude"
	"github.com/helderberto/grove/internal/agent/codex"
	"github.com/helderberto/grove/internal/agent/copilot"
	"github.com/helderberto/grove/internal/agent/gemini"
	"github.com/helderberto/grove/internal/agent/grok"
	"github.com/helderberto/grove/internal/cli"
	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

var version = "dev"

func main() {
	agents, err := defaultAgents()
	if err != nil {
		fmt.Fprintln(os.Stderr, "grove:", err)
		os.Exit(1)
	}
	cfgPath, err := config.Path()
	if err != nil {
		fmt.Fprintln(os.Stderr, "grove:", err)
		os.Exit(1)
	}
	info, _ := debug.ReadBuildInfo()
	env := cli.Env{
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Agents:  agents,
		Version: versionFrom(version, info),
		Getenv:  os.Getenv,
		Getwd:   os.Getwd,
		Pick: func(list []session.Session, o cli.PickOptions) (*session.Session, error) {
			favPath := config.FavoritesPath(cfgPath)
			favorites, err := config.ReadFavorites(favPath)
			if err != nil {
				return nil, err
			}
			m := ui.New(list, ui.Options{
				ShowGone: o.ShowGone, GroupByRepo: o.GroupByRepo, Inline: o.Inline, Height: o.Height, Icons: o.Icons, Keymap: o.Keymap, Theme: o.Theme, Save: cli.SaveSettings(cfgPath),
				Favorites: favorites, SaveFavorites: func(ids []string) error { return config.WriteFavorites(favPath, ids) },
			})
			return ui.Pick(m, ui.ProgramOptions(o.Inline)...)
		},
		Resume:    cli.DefaultLauncher().Resume,
		Worktrees: git.List,
		Dash: func(trees []git.Tree, o cli.PickOptions) (cli.DashResult, error) {
			d, err := ui.RunDash(ui.NewDash(trees, ui.DashOptions{Icons: o.Icons, Theme: o.Theme, Status: git.ReadStatus}), ui.ProgramOptions(false)...)
			return cli.DashResult{Session: d.Chosen(), Search: d.Search()}, err
		},
		ConfigPath: cfgPath,
	}
	os.Exit(cli.Run(os.Args[1:], env))
}

func defaultAgents() ([]agent.Agent, error) {
	claudeRoot, err := claude.DefaultRoot()
	if err != nil {
		return nil, err
	}
	copilotRoot, err := copilot.DefaultRoot()
	if err != nil {
		return nil, err
	}
	geminiRoot, err := gemini.DefaultRoot()
	if err != nil {
		return nil, err
	}
	grokRoot, err := grok.DefaultRoot()
	if err != nil {
		return nil, err
	}
	codexRoot, err := codex.DefaultRoot()
	if err != nil {
		return nil, err
	}
	claudeAgent := claude.New(claudeRoot)
	if cachePath, err := claude.DefaultCachePath(); err == nil {
		claudeAgent.WithCache(cachePath)
	}
	return []agent.Agent{claudeAgent, codex.New(codexRoot), grok.New(grokRoot), copilot.New(copilotRoot), gemini.New(geminiRoot)}, nil
}

func versionFrom(v string, info *debug.BuildInfo) string {
	if v != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return v
	}
	return info.Main.Version
}
