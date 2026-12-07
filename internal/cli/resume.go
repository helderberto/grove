package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/helderberto/grove/internal/session"
)

type Launcher struct {
	Chdir    func(dir string) error
	LookPath func(name string) (string, error)
	Exec     func(path string, argv []string) error
}

func DefaultLauncher() Launcher {
	return Launcher{
		Chdir:    os.Chdir,
		LookPath: exec.LookPath,
		Exec: func(path string, argv []string) error {
			return syscall.Exec(path, argv, os.Environ())
		},
	}
}

func (l Launcher) Resume(cmd []string, cwd string) error {
	if len(cmd) == 0 {
		return errors.New("empty resume command")
	}
	if err := l.Chdir(cwd); err != nil {
		return fmt.Errorf("chdir: %w", err)
	}
	path, err := l.LookPath(cmd[0])
	if err != nil {
		return err
	}
	return l.Exec(path, cmd)
}

func resume(chosen session.Session, env Env) int {
	for _, a := range env.Agents {
		if a.Name() != chosen.Agent {
			continue
		}
		if err := env.Resume(a.ResumeCmd(chosen), chosen.Cwd); err != nil {
			fmt.Fprintln(env.Stderr, "grove:", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(env.Stderr, "grove: no agent %q\n", chosen.Agent)
	return 1
}
