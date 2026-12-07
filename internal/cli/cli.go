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
	Pick           func(list []session.Session, showGone bool) (*session.Session, error)
	Resume         func(cmd []string, cwd string) error
	ConfigPath     string
}

const usage = `Usage:
  grove [--all]       open the session picker
  grove ls [--all]    print sessions as tab-separated rows
  grove config path   print the settings file path
  grove config init   write a default settings file
  grove --version

Flags:
`

func Run(args []string, env Env) int {
	var all, version bool
	fs := flag.NewFlagSet("grove", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() {
		fmt.Fprint(env.Stderr, usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&all, "all", false, "include sessions whose directory is gone")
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
	if cmd == "config" {
		return runConfig(fs.Arg(0), env)
	}
	if cmd != "" && cmd != "ls" {
		fmt.Fprintf(env.Stderr, "unknown command %q\n", cmd)
		fs.Usage()
		return 2
	}
	all, err = showGone(fs, all, env)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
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
	return pick(list, all, env)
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

func pick(list []session.Session, all bool, env Env) int {
	chosen, err := env.Pick(list, all)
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
