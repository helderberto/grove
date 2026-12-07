package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/session"
)

type Env struct {
	Stdout, Stderr io.Writer
	Agents         []agent.Agent
	Version        string
	Getenv         func(key string) string
	Pick           func(list []session.Session, opts PickOptions) (*session.Session, error)
	Resume         func(cmd []string, cwd string) error
}

type PickOptions struct {
	ShowGone, Icons bool
}

const usage = `Usage:
  grove [--all] [--icons]  open the session picker
  grove ls [--all]         print sessions as tab-separated rows
  grove --version

Flags:
`

func Run(args []string, env Env) int {
	var all, icons, version bool
	fs := flag.NewFlagSet("grove", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() {
		fmt.Fprint(env.Stderr, usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&all, "all", false, "include sessions whose directory is gone")
	fs.BoolVar(&icons, "icons", false, "show Nerd Font icons (also GROVE_ICONS=1)")
	fs.BoolVar(&version, "version", false, "print version")

	cmd, err := parse(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if version {
		fmt.Fprintf(env.Stdout, "grove %s\n", env.Version)
		return 0
	}
	if cmd != "" && cmd != "ls" {
		fmt.Fprintf(env.Stderr, "unknown command %q\n", cmd)
		fs.Usage()
		return 2
	}
	list, err := collect(env.Agents)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if cmd == "ls" {
		writeLs(env.Stdout, filterGone(list, all))
		return 0
	}
	return pick(list, PickOptions{ShowGone: all, Icons: icons || env.Getenv("GROVE_ICONS") == "1"}, env)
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

func pick(list []session.Session, opts PickOptions, env Env) int {
	chosen, err := env.Pick(list, opts)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if chosen == nil {
		return 0
	}
	for _, a := range env.Agents {
		if a.Name() != chosen.Agent {
			continue
		}
		if err := env.Resume(a.ResumeCmd(*chosen), chosen.Cwd); err != nil {
			fmt.Fprintln(env.Stderr, "grove:", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(env.Stderr, "grove: no agent %q\n", chosen.Agent)
	return 1
}
