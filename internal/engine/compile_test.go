package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCompileStartsWithFreshState(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "test.sma")
	output := filepath.Join(dir, "test.amx")
	compile := func(text string) (Output, []byte) {
		t.Helper()
		if err := os.WriteFile(source, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		result, err := Compile([]string{"amxxpc", source, "-o" + output})
		if err != nil {
			t.Fatal(err)
		}
		if result.Image == "" {
			return result, nil
		}
		data, err := os.ReadFile(result.Image)
		if err != nil {
			t.Fatal(err)
		}
		return result, data
	}

	const firstSource = "public first() {\n    return 17;\n}\n"
	first, expected := compile(firstSource)
	if first.Code != 0 || len(expected) == 0 {
		t.Fatalf("first compile failed: %+v", first)
	}
	failed, _ := compile("#include <state_test_missing>\n")
	if failed.Code != 2 || failed.Image != "" {
		t.Fatalf("failed compile returned %+v", failed)
	}
	last, actual := compile(firstSource)
	if last.Code != 0 || !bytes.Equal(expected, actual) {
		t.Fatalf("compile after a fatal diagnostic returned %+v", last)
	}
}
