package driver

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLimitArgumentsPreservePawnOptions(t *testing.T) {
	args := []string{"amxxpc", "example.sma", "--max-source-bytes=10", "-d2", "--max-input-bytes=20",
		"--max-output-bytes=30", "--max-source-reads=0", "--timeout=250ms", "TEST=4"}
	pawnArgs, limits, timeout, err := limitArguments(args)
	want := []string{"amxxpc", "example.sma", "-d2", "TEST=4"}
	if err != nil || !reflect.DeepEqual(pawnArgs, want) || limits.SourceBytes != 10 ||
		limits.InputBytes != 20 || limits.OutputBytes != 30 || limits.SourceReads != 0 || timeout != 250*time.Millisecond {
		t.Fatalf("got %v, %+v, %s, %v", pawnArgs, limits, timeout, err)
	}
}

func TestInvalidLimitIsAnOptionError(t *testing.T) {
	for _, option := range []string{"--timeout", "--timeout=-1s", "--max-source-bytes=-1", "--max-input-bytes=1024kb", "--max-output-bytes="} {
		var messages bytes.Buffer
		if code := Run([]string{"amxxpc", option}, strings.NewReader(""), &messages, &messages); code != 2 || !strings.Contains(messages.String(), "requires") {
			t.Fatalf("%s returned %d and %q", option, code, messages.String())
		}
	}
}

func TestRunLimitPreservesExistingPlugin(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "keep.sma")
	plugin := filepath.Join(dir, "keep.amxx")
	if err := os.WriteFile(source, []byte("public run() {\nreturn 1;\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const previous = "existing plugin"
	if err := os.WriteFile(plugin, []byte(previous), 0o600); err != nil {
		t.Fatal(err)
	}
	var messages bytes.Buffer
	args := []string{"amxxpc", "--max-source-reads=1", source, "-o" + plugin}
	if code := Run(args, strings.NewReader(""), &messages, &messages); code != 1 || !strings.Contains(messages.String(), "source read limit exceeded") {
		t.Fatalf("run returned %d and %q", code, messages.String())
	}
	if data, err := os.ReadFile(plugin); err != nil || string(data) != previous {
		t.Fatalf("existing plugin changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "keep.amx")); !os.IsNotExist(err) {
		t.Fatalf("compiler left a raw intermediate: %v", err)
	}
}
