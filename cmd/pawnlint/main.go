package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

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
	stockPath := flags.String("stock-amxx-include", "", "model stock AMXX 1.10.0.5490 using this sole angle include directory, no implicit prefix or extra defines (native only)")
	configPath := flags.String("config", "", "load JSON rule configuration (no automatic discovery)")
	format := flags.String("format", "text", "report format: text, json, sarif")
	failOn := flags.String("fail-on", "warning", "exit 1 for a finding at or above: info, warning, error, off")
	fix := flags.Bool("fix", false, "apply proven fixes to one explicit .sma file")
	dryRun := flags.Bool("dry-run", false, "preview proven fixes without writing")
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
	if *dryRun && *fix {
		return fail(errors.New("--dry-run and --fix are mutually exclusive"))
	}
	if *stockPath != "" && runtime.GOOS == "wasip1" {
		return fail(errors.New("--stock-amxx-include is unavailable on WASI; use an embedder to supply virtual SDK include bytes"))
	}
	if *fix && runtime.GOOS == "wasip1" {
		return fail(errors.New("--fix is unavailable on WASI Preview 1 because file permissions cannot be preserved"))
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
	var stock *pawnlint.StockIncludes
	if *stockPath != "" {
		var closeSDK func() error
		stock, closeSDK, err = openStockIncludes(*stockPath)
		if err != nil {
			return fail(err)
		}
		defer closeSDK()
	}
	var replace func(before, after []byte) error
	if *fix {
		dir, name, info, err := root.fixTarget(flags.Args())
		if err != nil {
			return fail(err)
		}
		defer dir.Close()
		replace = func(before, after []byte) error {
			return replaceLintSource(dir, name, info, before, after)
		}
	}
	files, err := root.inputs(flags.Args(), *stdinPath, stdin)
	if err != nil {
		return fail(err)
	}
	if *fix || *dryRun {
		for i, file := range files {
			edits, err := engine.PlanSafeEdits(file)
			if err != nil {
				return fail(err)
			}
			if len(edits) == 0 {
				continue
			}
			if *dryRun {
				for _, edit := range edits {
					if _, err := fmt.Fprintf(stderr, "pawnlint: %s: remove repeated tag at bytes [%d,%d)\n",
						printable(file.Path), edit.Start, edit.End); err != nil {
						return fail(err)
					}
				}
				continue
			}
			updated, err := pawnlint.ApplySafeEdits(file.Source, edits)
			if err != nil {
				return fail(err)
			}
			// A second pass must produce no more edits. This also ensures
			// any analysis error arises before the file is replaced.
			revised := file
			revised.Source = updated
			remaining, err := engine.PlanSafeEdits(revised)
			if err != nil {
				return fail(err)
			}
			if len(remaining) != 0 {
				return fail(errors.New("safe edits did not converge; source left unchanged"))
			}
			if err := replace(file.Source, updated); err != nil {
				return fail(err)
			}
			files[i] = revised
		}
	}
	for i := range files {
		files[i].StockIncludes = stock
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
