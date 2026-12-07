package pawnfmtcli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnfmt"
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const maxInputBytes = 16 << 20

type mode uint8

const (
	printSource mode = iota
	writeSource
	checkSource
	diffSource
)

// Run executes the formatter CLI without starting a subprocess.
func Run(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "%s: %v\n", name, err)
		return 2
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	write := flags.Bool("write", false, "replace changed files atomically")
	check := flags.Bool("check", false, "print paths that need formatting and exit 1 if any differ")
	diff := flags.Bool("diff", false, "print a unified diff without writing files")
	style := flags.String("style", "default", "base style preset: default, stock-tabs or strict")
	indent := flags.String("indent", "spaces", "indent style: spaces or tabs")
	width := flags.Int("width", 4, "number of spaces per indent level (1–16)")
	braces := flags.String("braces", "preserve", "inline brace style: preserve or space")
	escape := flags.String("escape", "caret", "initial Pawn escape character: caret or backslash")
	strict := flags.Bool("strict-semicolons", false, "expect explicit semicolons unless the source changes the mode")
	stdinName := flags.String("stdin-filename", "stdin", "display name for input read from stdin")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [options] [file | directory | - ...]\n", name)
		fmt.Fprintf(flags.Output(), "Without paths %s reads stdin. Directory operands are searched recursively.\n", name)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	action := printSource
	for _, option := range []struct {
		set  bool
		mode mode
	}{{*write, writeSource}, {*check, checkSource}, {*diff, diffSource}} {
		if option.set {
			if action != printSource {
				return fail(errors.New("--write, --check, and --diff are mutually exclusive"))
			}
			action = option.mode
		}
	}
	// WASI Preview 1 exposes neither Unix mode bits nor chmod. Do not silently
	// replace a host file with whatever permissions the runtime creates.
	if action == writeSource && runtime.GOOS == "wasip1" {
		return fail(errors.New("--write is unavailable on WASI Preview 1 because file permissions cannot be preserved"))
	}
	var escapeByte byte
	switch *escape {
	case "caret":
		escapeByte = '^'
	case "backslash":
		escapeByte = '\\'
	default:
		return fail(fmt.Errorf("unknown escape mode %q", *escape))
	}
	opts, err := pawnfmt.Preset(*style)
	if err != nil {
		return fail(err)
	}
	opts.Parse = syntax.ParseOptions{Options: syntax.Options{InitialEscape: escapeByte}, StrictSemicolons: *strict}
	// Explicit formatting flags override the preset regardless of argument order.
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "indent":
			opts.Indent = pawnfmt.IndentStyle(*indent)
		case "width":
			opts.Width = *width
		case "braces":
			opts.Braces = pawnfmt.BraceStyle(*braces)
		}
	})
	if opts.Width < 1 || opts.Width > 16 {
		return fail(errors.New("width must be from 1 to 16"))
	}
	// Validate options even for an empty selection.
	if _, err := pawnfmt.Format("", nil, opts); err != nil {
		return fail(err)
	}

	changed := false
	process := func(name string, raw []byte, replace func([]byte) error) error {
		result, err := pawnfmt.Format(name, raw, opts)
		if err != nil {
			return err
		}
		if result.Withheld {
			return errors.New("formatting withheld because the proposed edits changed the parsed source")
		}
		edited := len(result.Edits) != 0
		changed = changed || edited
		switch action {
		case printSource:
			_, err = io.Copy(stdout, bytes.NewReader(result.Source))
		case diffSource:
			if edited {
				err = writeDiff(stdout, name, raw, result.Source)
			}
		case checkSource:
			if edited {
				_, err = fmt.Fprintln(stdout, displayName(name))
			}
		case writeSource:
			if edited {
				err = replace(result.Source)
			}
		}
		return err
	}

	operands := flags.Args()
	readStdin := len(operands) == 0 || len(operands) == 1 && operands[0] == "-"
	if readStdin {
		if action == writeSource {
			return fail(errors.New("--write requires file or directory paths; cannot rewrite stdin"))
		}
		raw, err := readInput(stdin)
		if err == nil {
			err = process(*stdinName, raw, nil)
		}
		if err != nil {
			return fail(fmt.Errorf("%s: %w", displayName(*stdinName), err))
		}
	} else {
		if action == printSource && len(operands) != 1 {
			return fail(errors.New("multiple inputs require --write, --check, or --diff"))
		}
		files, err := selectFiles(operands, action != printSource)
		if err != nil {
			return fail(err)
		}
		for _, selected := range files {
			if err := selected.process(process); err != nil {
				return fail(fmt.Errorf("%s: %w", displayName(selected.name), err))
			}
		}
	}
	if action == checkSource && changed {
		return 1
	}
	return 0
}

func readInput(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxInputBytes {
		return nil, fmt.Errorf("input exceeds %d MiB", maxInputBytes>>20)
	}
	return data, nil
}
