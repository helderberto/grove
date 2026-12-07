package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/agent/claude"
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
	info, _ := debug.ReadBuildInfo()
	env := cli.Env{
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Agents:  []agent.Agent{claude.New(root)},
		Version: versionFrom(version, info),
		Pick: func(list []session.Session, o cli.PickOptions) (*session.Session, error) {
			m := ui.New(list, ui.Options{ShowGone: o.ShowGone, Inline: o.Inline, Height: o.Height})
			return ui.Pick(m, ui.ProgramOptions(o.Inline)...)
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
