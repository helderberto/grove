package main

import (
	"fmt"
	"os"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/agent/claude"
	"github.com/helderberto/grove/internal/agent/copilot"
	"github.com/helderberto/grove/internal/agent/gemini"
	"github.com/helderberto/grove/internal/agent/grok"
	"github.com/helderberto/grove/internal/cli"
	"github.com/helderberto/grove/internal/config"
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
		Pick: func(list []session.Session, showGone bool) (*session.Session, error) {
			return ui.Pick(ui.New(list, ui.Options{ShowGone: showGone}), tea.WithAltScreen())
		},
		Resume:     cli.DefaultLauncher().Resume,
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
	return []agent.Agent{claude.New(claudeRoot), grok.New(grokRoot), copilot.New(copilotRoot), gemini.New(geminiRoot)}, nil
}

func versionFrom(v string, info *debug.BuildInfo) string {
	if v != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return v
	}
	return info.Main.Version
}
