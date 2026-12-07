package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCompilerConfigProbeUsesProgramDirectory(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	dir := filepath.Join(root, "bin space")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "pawn.cfg"), "CONFIG_FROM_PROGRAM=41\r\n")
	write("pawn.cfg", "CONFIG_FROM_PROCESS=17\n")
	write("main.sma", "public result() { return CONFIG_FROM_PROGRAM; }\n")
	// Windows's legacy config derivation scans for a backslash; the other
	// generated variants scan for a slash. No actual executable is needed.
	argv0 := filepath.Join(dir, "amxxpc")
	if runtime.GOOS != "windows" {
		argv0 = filepath.ToSlash(argv0)
	}
	args := []string{argv0, "main.sma", "-d0", "-oplugin"}
	var diagnostics bytes.Buffer
	got, err := CompileWithSources(t.Context(), args, &diagnostics, nil, DefaultLimits(), Reproducibility{}, nil, false)
	if err != nil || got.Code != 0 || got.Kind != Image {
		t.Fatalf("program-adjacent config did not load: %+v, %v\n%s", got, err, &diagnostics)
	}
	diagnostics.Reset()
	got, err = CompileWithSources(t.Context(), args, &diagnostics, nil, DefaultLimits(), Reproducibility{}, nil, true)
	if err != nil || got.Code <= 1 || !bytes.Contains(diagnostics.Bytes(), []byte("CONFIG_FROM_PROGRAM")) {
		t.Fatalf("ignoreConfig did not bypass the ambient probe: %+v, %v\n%s", got, err, &diagnostics)
	}
}
