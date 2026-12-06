// pawnwatch monitors configured virtual Pawn translations without writing
// artifacts or changing the legacy compile command.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/projectwatch"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("pawnwatch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	fileName := flags.String("config", "pawnproject.json", "JSON project configuration path")
	once := flags.Bool("once", false, "build each target once and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: pawnwatch [-config pawnproject.json] [-once]")
		fmt.Fprintln(stderr, "Builds stay in memory; no files are written.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	fail := func(err error) int { fmt.Fprintf(stderr, "pawnwatch: %v\n", err); return 2 }
	if flags.NArg() != 0 {
		return fail(errors.New("unexpected positional argument"))
	}
	configPath, err := filepath.Abs(*fileName)
	if err != nil {
		return fail(err)
	}
	conf, err := os.Open(configPath)
	if err != nil {
		return fail(err)
	}
	plan, err := projectwatch.Load(conf)
	conf.Close()
	if err != nil {
		return fail(fmt.Errorf("%s: %w", configPath, err))
	}
	base, err := os.OpenRoot(filepath.Dir(configPath))
	if err != nil {
		return fail(err)
	}
	defer base.Close()
	root, err := base.OpenRoot(filepath.FromSlash(plan.Workspace))
	if err != nil {
		return fail(err)
	}
	defer root.Close()
	var sdk fs.FS
	if plan.SDK != "" {
		sdkRoot, err := base.OpenRoot(filepath.FromSlash(plan.SDK))
		if err != nil {
			return fail(err)
		}
		defer sdkRoot.Close()
		sdk = sdkRoot.FS()
	}
	watch, err := projectwatch.New(plan, configPath, root.FS(), sdk)
	if err != nil {
		return fail(err)
	}
	build := func(t time.Time) (bool, error) {
		events, err := watch.Step(ctx, t)
		failed := false
		for _, event := range events {
			for _, diagnostic := range event.Build.Result.Diagnostics {
				if _, e := fmt.Fprintf(stderr, "%s: %s:%d: %s %d: %s\n", event.Target, diagnostic.File, diagnostic.Line, diagnostic.Severity, diagnostic.Code, diagnostic.Message); e != nil {
					return false, e
				}
			}
			if event.Err != nil {
				failed = true
				if _, e := fmt.Fprintf(stderr, "%s: %v\n", event.Target, event.Err); e != nil {
					return false, e
				}
			} else if image := event.Build.Result.Artifact; image != nil {
				hash := sha256.Sum256(image.Bytes)
				if _, e := fmt.Fprintf(out, "%s: %s (%d bytes, sha256 %x)\n", event.Target, image.Name, len(image.Bytes), hash); e != nil {
					return false, e
				}
			}
		}
		return failed, err
	}
	failed, err := build(time.Now())
	if errors.Is(err, context.Canceled) {
		return 0
	}
	if err != nil {
		return fail(err)
	}
	if *once {
		if failed {
			return 1
		}
		return 0
	}
	ticker := time.NewTicker(plan.Poll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return 0
		case now := <-ticker.C:
			if _, err := build(now); errors.Is(err, context.Canceled) {
				return 0
			} else if err != nil {
				return fail(err)
			}
		}
	}
}
