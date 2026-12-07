package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strconv"

	"github.com/wopox1337/go-amxx-compiler/internal/batch"
)

// runParallel is opt-in. The legacy compiler still owns all other modes,
// including argument semantics and the legacy compiler log/pager.
func runParallel(ctx context.Context, args []string, executable, dir string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "compile --jobs requires a worker count")
		return 2
	}
	workers, err := strconv.Atoi(args[0])
	if err != nil || workers < 1 || workers > batch.MaxWorkers {
		fmt.Fprintf(stderr, "compile --jobs: worker count must be between 1 and %d\n", batch.MaxWorkers)
		return 2
	}
	sources := args[1:]
	if len(sources) == 0 {
		sources, err = batch.Discover(dir, false, true)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	jobs, err := (batch.Options{Directory: dir}).Plan(sources)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	results, err := batch.BuildParallel(ctx, jobs, executable, workers)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	exit := 0
	for i, r := range results {
		fmt.Fprintf(stdout, "Compiling %s\n", filepath.Base(jobs[i].Source))
		fmt.Fprint(stdout, r.Stdout, r.Stderr)
		switch {
		case r.Err != nil:
			fmt.Fprintln(stdout, r.Err)
			exit = 1
		case r.ExitCode != 0:
			fmt.Fprintf(stdout, "Compiler exit code %d\n", r.ExitCode)
			exit = 1
		default:
			fmt.Fprintln(stdout, "Saved", jobs[i].Target)
		}
	}
	if ctx.Err() != nil {
		return 130
	}
	return exit
}
