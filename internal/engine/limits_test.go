package engine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerLimits(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "bounded.sma")
	header := filepath.Join(dir, "value.inc")
	const main = "#include \"value.inc\"\npublic result() {\n    return VALUE;\n}\n"
	if err := os.WriteFile(entry, []byte(main), 0o600); err != nil {
		t.Fatal(err)
	}
	const include = "#define VALUE 13\n"
	if err := os.WriteFile(header, []byte(include), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, flag, want string
		limits           Limits
	}{
		{"file", "", "source byte limit", Limits{SourceBytes: int64(len(main) - 1)}},
		{"includes", "", "source byte limit", Limits{InputBytes: int64(len(main) + len(include) - 1)}},
		{"reads", "", "source read limit", Limits{SourceReads: 1}},
		{"raw AMX", "", "output exceeds", Limits{OutputBytes: 16}},
		{"assembly", "-a", "output exceeds", Limits{OutputBytes: 16}},
		{"listing", "-l", "output exceeds", Limits{OutputBytes: 16}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "output")
			args := []string{"amxxpc", entry, "-o" + out}
			if tc.flag != "" {
				args = append(args, tc.flag)
			}
			result, err := CompileContext(context.Background(), args, io.Discard, nil, tc.limits)
			if err == nil || !strings.Contains(err.Error(), tc.want) || result.Path != "" {
				t.Fatalf("compile with %+v returned %+v, %v", tc.limits, result, err)
			}
			files, err := os.ReadDir(filepath.Dir(out))
			if err != nil || len(files) != 0 {
				t.Fatalf("an aborted compilation left output: %v, %v", files, err)
			}
		})
	}

	t.Run("success at exact input extent", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "output")
		args := []string{"amxxpc", entry, "-o" + out}
		result, err := CompileContext(context.Background(), args, io.Discard, nil, Limits{SourceBytes: int64(len(main))})
		if err != nil || result.Code != 0 || result.Path == "" {
			t.Fatalf("compile returned %+v, %v", result, err)
		}
		got, err := os.ReadFile(result.Path)
		if err != nil {
			t.Fatal(err)
		}
		result, err = Compile(args, io.Discard)
		if err != nil || result.Code != 0 {
			t.Fatalf("default compile returned %+v, %v", result, err)
		}
		want, err := os.ReadFile(result.Path)
		if err != nil || !bytes.Equal(want, got) {
			t.Fatalf("bounded output diverged from legacy path: %v", err)
		}
	})
}

type cancelWriter struct{ cancel context.CancelFunc }

func (w cancelWriter) Write(data []byte) (int, error) {
	w.cancel()
	return len(data), nil
}

func TestCompileCancellationDuringInvocation(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "sample.sma")
	if err := os.WriteFile(source, []byte("#include \"sample.inc\"\npublic result() {\n    return VALUE;\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sample.inc"), []byte("#define VALUE 17\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	args := []string{"amxxpc", source, "-h", "-o" + filepath.Join(dir, "sample.amx")}
	result, err := CompileContext(ctx, args, cancelWriter{cancel}, nil, DefaultLimits())
	if !errors.Is(err, context.Canceled) || result.Path != "" {
		t.Fatalf("canceled compilation returned %+v, %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sample.amx")); !os.IsNotExist(err) {
		t.Fatalf("canceled compiler left an output: %v", err)
	}
}

func TestCompileCancellationBeforeStart(t *testing.T) {
	// Occupying the single slot proves waiting for libc's process-wide
	// state is cancellable rather than waiting indefinitely on a mutex.
	if err := compileGate.Acquire(t.Context(), compilePermits); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { compileGate.Release(compilePermits) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := CompileContext(ctx, []string{"amxxpc", "sample.sma"}, nil, nil, DefaultLimits())
	if !errors.Is(err, context.Canceled) || result.Path != "" {
		t.Fatalf("waiting compiler returned %+v, %v", result, err)
	}
}
