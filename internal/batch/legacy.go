package batch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Legacy struct {
	Executable, Directory string
	Input                 io.Reader
	Stdout, Stderr        io.Writer
	Terminal              bool
}

func (l Legacy) runUnix(ctx context.Context, sources []string) int {
	if len(sources) == 0 {
		names, err := Discover(l.Directory, false, false)
		if err != nil {
			fmt.Fprintln(l.Stderr, err)
			return 1
		}
		for _, name := range names {
			sources = append(sources, filepath.Base(name))
		}
		if len(sources) == 0 {
			sources = []string{"*.sma"}
		}
	}
	if err := os.Mkdir(filepath.Join(l.Directory, "compiled"), 0o777); err != nil && !errors.Is(err, os.ErrExist) {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	log, err := os.CreateTemp("", "amxx-compile-*.log")
	if err != nil {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	defer os.Remove(log.Name())
	defer log.Close()

	compiler := filepath.Join(l.Directory, CompilerName())
	for _, name := range sources {
		fmt.Fprintf(l.Stdout, "Compiling %s ...", name)
		destination := filepath.Join("compiled", artifactName(name, Plugin))
		result := RunProcess(ctx, compiler, l.Directory, name, "-o"+destination)
		fmt.Fprint(l.Stderr, result.Stderr)
		if result.Err != nil {
			if ctx.Err() != nil {
				return 130
			}
			fmt.Fprintln(l.Stderr, result.Err)
		}
		if _, err := log.WriteString(result.Stdout); err != nil {
			fmt.Fprintln(l.Stderr, err)
			return 1
		}
		fmt.Fprintln(l.Stdout, "done")
	}
	if err := log.Close(); err != nil {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	if err := ShowLog(ctx, log.Name(), l.Directory, l.Input, l.Stdout, l.Stderr, l.Terminal); err != nil {
		if ctx.Err() != nil {
			return 130
		}
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	return 0
}
