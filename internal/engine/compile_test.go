package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func TestParallelResponseAndCodepageInvocations(t *testing.T) {
	// Legacy -c accepts at most 12 bytes, so use short paths within the test
	// directory. The process directory is selected only by the test and never
	// changed by these invocations.
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("pawn.cfg", []byte("CONFIG_CONST=41\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	type fixture struct {
		args []string
		want []byte
	}
	var fixtures []fixture
	for i, mapped := range []int{0x20ac, 0x0401, 0x00a3} {
		relative := "p" + strconv.Itoa(i)
		dir := filepath.Join(root, relative)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		path := func(name string) string { return filepath.Join(dir, name) }
		write := func(name, contents string) {
			t.Helper()
			if err := os.WriteFile(path(name), []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var table strings.Builder
		for c := range 128 {
			fmt.Fprintf(&table, "0x%02X 0x%04X\r\n", c, c)
		}
		fmt.Fprintf(&table, "0x80 0x%04X\r\n", mapped)
		write("pg.txt", table.String())
		write("flags.rsp", "-c"+filepath.Join(relative, "pg.txt")+" VALUE="+strconv.Itoa(i+1)+"\r\n")
		write("build.rsp", "@"+filepath.Join(relative, "flags.rsp")+"\n")
		write("main.sma", "public result() {\n    return CONFIG_CONST + VALUE + '\x80';\n}\n")
		fixtures = append(fixtures, fixture{args: []string{
			"amxxpc", "@" + filepath.Join(relative, "build.rsp"), filepath.Join(relative, "main.sma"), "-d0", "-o" + filepath.Join(relative, "plugin"),
		}})
	}
	run := func(args []string) ([]byte, error) {
		var report bytes.Buffer
		out, err := CompileWithSources(t.Context(), args, &report, nil, DefaultLimits(), Reproducibility{}, nil, false)
		if err != nil || out.Code != 0 {
			return nil, fmt.Errorf("compile status %d: %v\n%s", out.Code, err, &report)
		}
		return os.ReadFile(out.Path)
	}
	for i := range fixtures {
		data, err := run(fixtures[i].args)
		if err != nil || len(data) == 0 {
			t.Fatalf("serial build %d: %v", i, err)
		}
		fixtures[i].want = data
		for j := range i {
			if bytes.Equal(fixtures[j].want, fixtures[i].want) {
				t.Fatalf("fixtures %d and %d did not produce different images", i, j)
			}
		}
	}
	type outcome struct {
		index int
		data  []byte
		err   error
	}
	results := make(chan outcome, len(fixtures))
	for i, fixture := range fixtures {
		go func() {
			for range 3 {
				data, err := run(fixture.args)
				if err != nil || !bytes.Equal(data, fixture.want) {
					results <- outcome{index: i, data: data, err: err}
					return
				}
			}
			results <- outcome{index: i, data: fixture.want}
		}()
	}
	for range fixtures {
		out := <-results
		if out.err != nil || !bytes.Equal(out.data, fixtures[out.index].want) {
			t.Errorf("fixture %d did not match its serial output: %v", out.index, out.err)
		}
	}
}
