package batch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == WorkerFlag {
		// Exercise the actual subprocess + staging boundary without making
		// this package depend on the compiler or a platform-specific shell.
		b, err := os.ReadFile(os.Args[2])
		if err != nil {
			os.Exit(2)
		}
		for _, opt := range os.Args[3:] {
			if path, ok := strings.CutPrefix(opt, "-o"); ok {
				if os.WriteFile(path, b, 0o600) != nil {
					os.Exit(2)
				}
			}
		}
		if string(b) == "rejected" {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestParallelBatchPublishesOnlySuccess(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("first.sma", "rejected")
	write("second.sma", "new data")
	if err := os.Mkdir(filepath.Join(dir, "compiled"), 0o700); err != nil {
		t.Fatal(err)
	}
	write("compiled/first.amxx", "known good")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	jobs, err := (Options{Directory: dir}).Plan([]string{"first.sma", "second.sma"})
	if err != nil {
		t.Fatal(err)
	}
	results, err := BuildParallel(t.Context(), jobs, executable, 2)
	if err != nil || len(results) != 2 || results[0].ExitCode != 1 || results[0].Err != nil || results[1].ExitCode != 0 || results[1].Err != nil {
		t.Fatalf("unexpected batch results: %+v, %v", results, err)
	}
	for i, want := range []string{"known good", "new data"} {
		b, err := os.ReadFile(jobs[i].Target)
		if string(b) != want || err != nil {
			t.Fatalf("artifact %d = %q, %v; want %q", i, b, err, want)
		}
	}
	if files, err := os.ReadDir(filepath.Join(dir, "compiled")); err != nil || len(files) != 2 {
		t.Fatalf("unexpected staging leftovers: %v, %v", files, err)
	}
}
