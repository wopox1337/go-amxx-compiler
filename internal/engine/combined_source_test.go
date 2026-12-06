package engine

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMultiSourcePreservesInputsAndSharedTables(t *testing.T) {
	operators, unary, opcodes, peephole := op1, unopers, opcodelist, sequences_cmp
	dir := t.TempDir()
	first, second := filepath.Join(dir, "entry point.sma"), filepath.Join(dir, "helper.sma")
	source := map[string]string{
		first:  "native retain(const value[]);\npublic result() { new value = helper(); retain(__FILE__); return value + 1; }",
		second: "stock helper() { new value = 42; retain(__FILE__); return -value; }\n",
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for name, contents := range source {
		write(name, contents)
	}
	checkState := func() {
		t.Helper()
		if !reflect.DeepEqual(operators, op1) || !reflect.DeepEqual(unary, unopers) ||
			!reflect.DeepEqual(opcodes, opcodelist) || !reflect.DeepEqual(peephole, sequences_cmp) {
			t.Fatal("an invocation changed a shared translation table")
		}
		for name, contents := range source {
			if data, err := os.ReadFile(name); err != nil || string(data) != contents {
				t.Fatalf("changed an input file %q: %v", name, err)
			}
		}
	}
	var expected []byte
	for i, flags := range [][]string{{"-d0"}, {"-d3"}, {"-d0"}} {
		argv := append([]string{"amxxpc", first, second, "-C-", "-o" + filepath.Join(dir, "sample.amx")}, flags...)
		var diagnostics bytes.Buffer
		result, err := CompileContext(context.Background(), argv, &diagnostics, nil, DefaultLimits())
		if err != nil || result.Code > 1 || result.Kind != Image {
			t.Fatalf("case %d: %+v, %v: %s", i, result, err, &diagnostics)
		}
		output, err := os.ReadFile(result.Path)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			expected = output
		}
		if i == 2 && !bytes.Equal(expected, output) {
			t.Fatal("an intervening no-optimisation build changed the AMX image")
		}
		for _, name := range []string{"entry point.sma", "helper.sma"} {
			var cells []byte
			for _, b := range []byte(name + "\x00") {
				cells = append(cells, b, 0, 0, 0)
			}
			if !bytes.Contains(output, cells) {
				t.Fatalf("case %d: missing __FILE__ value %q", i, name)
			}
		}
		checkState()
	}
	source[second] += "public broken() { return MISSING_VALUE; }\n"
	write(second, source[second])
	failed, err := Compile([]string{"amxxpc", first, second, "-o" + filepath.Join(dir, "bad.amx")}, nil)
	if err != nil || failed.Code <= 1 {
		t.Fatalf("expected a Pawn diagnostic for malformed input: %+v, %v", failed, err)
	}
	checkState()
}

func TestReserveCombinedSourceFallsBackToProject(t *testing.T) {
	dir := t.TempDir()
	dirs := []string{filepath.Join(dir, "unavailable"), dir}
	first, err := reserveCombinedSource(dirs)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := reserveCombinedSource(dirs)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if first.Name() == second.Name() || filepath.Dir(first.Name()) != dir || filepath.Dir(second.Name()) != dir {
		t.Fatalf("unexpected temporary names: %q, %q", first.Name(), second.Name())
	}
}
