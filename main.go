package main

import (
	"fmt"
	"os"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/agent/claude"
	"github.com/helderberto/grove/internal/agent/codex"
	"github.com/helderberto/grove/internal/cli"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

var version = "dev"

func main() {
	root, err := claude.DefaultRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "grove:", err)
		os.Exit(1)
	}
	codexRoot, err := codex.DefaultRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "grove:", err)
		os.Exit(1)
	}
	info, _ := debug.ReadBuildInfo()
	env := cli.Env{
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Agents:  []agent.Agent{claude.New(root), codex.New(codexRoot)},
		Version: versionFrom(version, info),
		Pick: func(list []session.Session, showGone bool) (*session.Session, error) {
			return ui.Pick(ui.New(list, ui.Options{ShowGone: showGone}), tea.WithAltScreen())
		},
		Resume: cli.DefaultLauncher().Resume,
	}
	os.Exit(cli.Run(os.Args[1:], env))
}

func versionFrom(v string, info *debug.BuildInfo) string {
	if v != "dev" || info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return v
	}
	return info.Main.Version
}
