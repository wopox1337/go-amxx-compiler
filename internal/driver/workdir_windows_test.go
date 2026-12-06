package driver

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsInvocationDirectory(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("pawn.cfg", "-Dfirst\n")
	write(`first\settings.rsp`, "-D..\\project @compile.rsp\n")
	write(`project\compile.rsp`, "-iinclude -cpages\\a.txt -oout\\compiled.amxx -rout\\reference.xml\n")
	// A selected codepage replaces Pawn's default byte map. Its ASCII
	// mappings must remain usable for source patterns such as #define VALUE.
	var codepage strings.Builder
	for i := range 128 {
		fmt.Fprintf(&codepage, "0x%02X 0x%04X\r\n", i, i)
	}
	codepage.WriteString("0x80 0x20AC\r\n")
	write(`project\pages\a.txt`, codepage.String())
	write(`project\main.sma`, "#include <values>\npublic result() { return VALUE; }\n")
	write(`project\include\values.inc`, "#define VALUE 42\n")
	if err := os.Mkdir(filepath.Join("project", "out"), 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	run := func(args ...string) int {
		t.Helper()
		out.Reset()
		errOut.Reset()
		status := Run(args, strings.NewReader(""), &out, &errOut)
		if current, err := os.Getwd(); err != nil || current != cwd {
			t.Fatalf("compiler changed the process CWD: was %q, now %q (%v)", cwd, current, err)
		}
		return status
	}
	if status := run("amxxpc", "@settings.rsp", "-Ddoes-not-exist", "main.sma"); status != 0 {
		t.Fatalf("compile with config and nested response overrides: %d: %s %s", status, &out, &errOut)
	}
	for _, name := range []string{`project\out\compiled.amxx`, `project\out\reference.xml`} {
		if info, err := os.Stat(name); err != nil || info.Size() == 0 {
			t.Fatalf("expected nonempty %q in invocation directory: %v", name, err)
		}
	}
	if _, err := os.Stat(`project\out\compiled.amx`); !os.IsNotExist(err) {
		t.Fatalf("raw intermediate was not removed: %v", err)
	}
	// A second request selects another invocation directory. The rich excerpt
	// reads from that directory without putting its absolute path in diagnostics.
	write(`second\broken.sma`, "public fail() {\nreturn UNKNOWN_WORKDIR_VALUE;\n}\n")
	if status := run("amxxpc", "-D..\\second", "broken.sma", "--diagnostics=rich"); status == 0 ||
		!strings.Contains(out.String(), "broken.sma:2:") ||
		!strings.Contains(out.String(), "| return UNKNOWN_WORKDIR_VALUE;") {
		t.Fatalf("missing rich diagnostic from second invocation: %d: %s %s", status, &out, &errOut)
	}
	if status := run("amxxpc", "-D..\\second", "broken.sma", "-eerrors.txt"); status == 0 {
		t.Fatalf("expected broken source to fail with an error output file: %s %s", &out, &errOut)
	}
	if data, err := os.ReadFile(`second\errors.txt`); err != nil || !bytes.Contains(data, []byte("UNKNOWN_WORKDIR_VALUE")) {
		t.Fatalf("missing invocation-relative error file: %s, %v", data, err)
	}
}
