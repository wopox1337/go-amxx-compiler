package pawnlintcli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnfmt"
	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

const checkSnapshotLimit = 32 << 20

// Check reads one bounded snapshot of explicit Pawn sources and uses it for
// both format checking and lint. It never writes, runs a compiler, or recurses.
func Check(name string, args []string, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "%s: %s\n", name, printable(err.Error()))
		return exitFailure
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("lint-config", "", "optional project-relative JSON lint config")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [--lint-config file.json] file.sma [file.inc ...]\n", name)
		fmt.Fprintln(flags.Output(), "Checks formatting and lint on the listed files without writing.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitFailure
	}
	if flags.NArg() == 0 || flags.NArg() > 128 {
		return fail(errors.New("specify 1 to 128 project-relative .sma or .inc paths"))
	}
	root, err := openProject(".")
	if err != nil {
		return fail(err)
	}
	defer root.dir.Close()
	relative := func(path string) (string, error) {
		if !filepath.IsLocal(path) || strings.HasPrefix(path, "-") {
			return "", fmt.Errorf("expected a project-relative path, got %q", path)
		}
		return root.relative(path)
	}
	var paths []string
	for _, path := range flags.Args() {
		file, err := relative(path)
		if err != nil {
			return fail(err)
		}
		switch strings.ToLower(filepath.Ext(file)) {
		case ".sma", ".inc":
			paths = append(paths, file)
		default:
			return fail(fmt.Errorf("unsupported input %q: expected .sma or .inc", path))
		}
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)
	config := pawnlint.Config{}
	if *configPath != "" {
		path, err := relative(*configPath)
		if err != nil {
			return fail(err)
		}
		source, err := root.read(path, configLimit)
		if err != nil {
			return fail(err)
		}
		config, err = decodeConfig(source)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", path, err))
		}
	}
	engine, err := pawnlint.New(config)
	if err != nil {
		return fail(err)
	}
	files := make([]pawnlint.File, 0, len(paths))
	remaining := int64(checkSnapshotLimit)
	for _, path := range paths {
		source, err := root.read(path, min(sourceLimit, remaining))
		if err != nil {
			return fail(err)
		}
		remaining -= int64(len(source))
		files = append(files, pawnlint.File{Path: path, Source: source})
	}
	var changed []string
	for _, file := range files {
		formatted, err := pawnfmt.Format(file.Path, file.Source, pawnfmt.Options{})
		if err != nil {
			return fail(fmt.Errorf("%s: %w", file.Path, err))
		}
		if formatted.Withheld {
			return fail(fmt.Errorf("%s: formatter could not verify a safe result", file.Path))
		}
		if len(formatted.Edits) != 0 {
			changed = append(changed, file.Path)
		}
	}
	findings, err := engine.Analyze(files...)
	if err != nil {
		return fail(err)
	}
	for _, path := range changed {
		if _, err := fmt.Fprintf(stdout, "%s: needs formatting\n", printable(path)); err != nil {
			return fail(err)
		}
	}
	if err := report(stdout, "text", files, findings); err != nil {
		return fail(err)
	}
	if len(changed) != 0 {
		return exitFindings
	}
	for _, item := range findings {
		if severityRank(item.Severity) >= severityRank(pawnlint.Warning) {
			return exitFindings
		}
	}
	return exitOK
}
