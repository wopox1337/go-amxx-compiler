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
		result, err := Compile([]string{"amxxpc", source, "-o" + output}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.Path == "" {
			return result, nil
		}
		data, err := os.ReadFile(result.Path)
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
	if failed.Code != 2 || failed.Path != "" {
		t.Fatalf("failed compile returned %+v", failed)
	}
	last, actual := compile(firstSource)
	if last.Code != 0 || !bytes.Equal(expected, actual) {
		t.Fatalf("compile after a fatal diagnostic returned %+v", last)
	}
}

func TestCompileRoutesTraceAndReportToInvocationWriter(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "one.sma")
	if err := os.WriteFile(source, []byte("#include \"helper.inc\"\npublic fn() {\n    return VALUE;\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "helper.inc"), []byte("#define VALUE 5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	report := filepath.Join(dir, "symbols.xml")
	output, err := Compile([]string{"amxxpc", "-h", "-r" + report, source, "-o" + filepath.Join(dir, "one")}, &out)
	if err != nil || output.Code != 0 {
		t.Fatalf("compile returned %+v, %v\n%s", output, err, out.String())
	}
	for _, text := range []string{"Note: including file:", "helper.inc"} {
		if !bytes.Contains(out.Bytes(), []byte(text)) {
			t.Fatalf("missing %q in invocation output: %s", text, out.String())
		}
	}
	xml, err := os.ReadFile(report)
	if err != nil || !bytes.Contains(xml, []byte("</doc>")) {
		t.Fatalf("missing XML report: %v\n%s", err, xml)
	}
}
