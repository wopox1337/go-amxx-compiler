package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/wopox1337/go-amxx-compiler/internal/batch"
	"github.com/wopox1337/go-amxx-compiler/internal/compiletui"
	"github.com/wopox1337/go-amxx-compiler/internal/driver"
	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	args := argv[1:]
	if len(args) > 0 {
		switch args[0] {
		case batch.WorkerFlag:
			return driver.Worker(append([]string{argv[0]}, args[1:]...), os.Stdout)
		case "--help", "-h", "-?":
			fmt.Print(identity.Banner, "Usage: compile [file.sma ...]\n       compile --tui [file.sma ...]\n       compile --jobs N [file.sma ...]\n\nWith no files, compile uses the Pawn sources in the current directory.\n--tui opens source selection, build options and the compilation log.\n--jobs runs an isolated noninteractive batch and prints results in source order.\n")
			return 0
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	interactive := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
	if len(args) > 0 && args[0] == "--tui" {
		if !interactive {
			fmt.Fprintln(os.Stderr, "compile --tui requires a terminal on stdin and stdout")
			return 2
		}
		if err := compiletui.Run(ctx, executable, dir, args[1:], os.Stdin, os.Stdout); err != nil {
			if ctx.Err() != nil || errors.Is(err, tea.ErrProgramKilled) {
				return 130
			}
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if len(args) > 0 && args[0] == "--jobs" {
		return runParallel(ctx, args[1:], executable, dir, os.Stdout, os.Stderr)
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	return (batch.Legacy{
		Executable: executable, Directory: dir, Input: os.Stdin,
		Stdout: os.Stdout, Stderr: os.Stderr, Terminal: interactive,
	}).Run(ctx, args)
}
