package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

const (
	exitOK       = 0
	exitFindings = 1
	exitFailure  = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "pawnlint: %s\n", printable(err.Error()))
		return exitFailure
	}
	flags := flag.NewFlagSet("pawnlint", flag.ContinueOnError)
	flags.SetOutput(stderr)
	rootPath := flags.String("root", ".", "project root for input paths, config, and reported names")
	configPath := flags.String("config", "", "load JSON rule configuration (no automatic discovery)")
	format := flags.String("format", "text", "report format: text, json, sarif")
	failOn := flags.String("fail-on", "warning", "exit 1 for a finding at or above: info, warning, error, off")
	stdinPath := flags.String("stdin-path", "", "project-relative virtual path for the '-' input (default stdin.sma)")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: pawnlint [options] [file|directory|- ...]")
		fmt.Fprintln(flags.Output(), "With no input paths, analyze the project root recursively.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitFailure
	}
	if *format != "text" && *format != "json" && *format != "sarif" {
		return fail(fmt.Errorf("unknown report format %q", *format))
	}
	threshold := severityRank(pawnlint.Severity(*failOn))
	if threshold < 0 {
		return fail(fmt.Errorf("invalid failure threshold %q", *failOn))
	}

	root, err := openProject(*rootPath)
	if err != nil {
		return fail(err)
	}
	defer root.dir.Close()
	config := pawnlint.Config{}
	if *configPath != "" {
		name, err := root.relative(*configPath)
		if err != nil {
			return fail(err)
		}
		source, err := root.read(name, configLimit)
		if err != nil {
			return fail(err)
		}
		config, err = decodeConfig(source)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", name, err))
		}
	}
	engine, err := pawnlint.New(config)
	if err != nil {
		return fail(err)
	}
	files, err := root.inputs(flags.Args(), *stdinPath, stdin)
	if err != nil {
		return fail(err)
	}
	findings, err := engine.Analyze(files...)
	if err != nil {
		return fail(err)
	}
	if err := report(stdout, *format, files, findings); err != nil {
		return fail(fmt.Errorf("write report: %w", err))
	}
	if threshold > 0 {
		for _, finding := range findings {
			if severityRank(finding.Severity) >= threshold {
				return exitFindings
			}
		}
	}
	return exitOK
}

func severityRank(s pawnlint.Severity) int {
	switch s {
	case pawnlint.Off:
		return 0
	case pawnlint.Info:
		return 1
	case pawnlint.Warning:
		return 2
	case pawnlint.Error:
		return 3
	default:
		return -1
	}
}
