package compat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These fixtures are the executable compiler-behavior side of the raw source
// contract in docs/pawn-dialect.md. The future syntax layer has additional
// lossless round-trip requirements independent of compiler acceptance.
func TestPawnDialectFixtures(t *testing.T) {
	compiler := buildCompiler(t)
	reference := os.Getenv("AMXX_REFERENCE")
	if reference != "" {
		reference = absolute(t, reference)
	}
	for _, tc := range []struct {
		stem, diagnostic string
		exit             int
		lfToCRLF         bool
	}{
		{stem: "caret_optional"},
		{stem: "escape_and_include", lfToCRLF: true},
		{stem: "missing_semicolon", exit: 1, diagnostic: "error 001"},
	} {
		t.Run(tc.stem, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range []string{tc.stem + ".sma", "dialect_values.inc"} {
				raw, err := os.ReadFile(filepath.Join("testdata", "dialect", name))
				if err != nil {
					t.Fatal(err)
				}
				source := string(raw)
				if tc.lfToCRLF {
					source = strings.ReplaceAll(source, "\n", "\r\n")
				}
				writeFile(t, filepath.Join(dir, name), source)
			}
			args := []string{tc.stem + ".sma", "-oresult", "-d0", "-E"}
			got := runCompiler(t, compiler, dir, args)
			if got.exit != tc.exit || !strings.Contains(got.stdout, tc.diagnostic) {
				t.Fatalf("exit %d, want %d and %q:\n%s", got.exit, tc.exit, tc.diagnostic, got.stdout)
			}
			if tc.exit == 0 {
				decodePlugin(t, got.files["result.amxx"])
				if reference != "" {
					compare(t, got, runCompiler(t, reference, dir, args))
				}
			} else if len(got.files["result.amxx"]) != 0 {
				t.Fatal("strict semicolon failure unexpectedly produced an AMXX artifact")
			}
		})
	}
}
