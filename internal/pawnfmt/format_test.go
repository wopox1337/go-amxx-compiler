package pawnfmt

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestGolden(t *testing.T) {
	const input = `enum State{
Ready,
Busy
}
public demo(n){
new packed[4]
packed{0} = 'a'
if (n){
demo(n - 1)
} else
demo(0)
switch(n)
{
case 0:
{
return __LINE__
}
default: return 0
}
}
`
	const want = `enum State {
  Ready,
  Busy
}
public demo(n) {
  new packed[4]
  packed{0} = 'a'
  if (n) {
    demo(n - 1)
  } else
    demo(0)
  switch(n)
  {
    case 0:
    {
      return __LINE__
    }
    default: return 0
  }
}
`
	expect(t, input, want, Options{Width: 2, Braces: SpaceBraces})
	expect(t, input, strings.ReplaceAll(want, "  ", "\t"), Options{Indent: Tabs, Braces: SpaceBraces})
	expect(t, input, strings.NewReplacer("State {", "State{", "demo(n) {", "demo(n){", "(n) {", "(n){").Replace(want), Options{Width: 2})
}

func TestProtectedBoundaries(t *testing.T) {
	const input = "\ufeffpublic demo()\r\n" +
		"{\r\n" +
		"returnable(\r\n" +
		"        30,\r\n" +
		"  40);\r\n" +
		" #define SUM(%1,%2) ((%1) + \\\r\n" +
		"   (%2))\r\n" +
		"#if IS_UNKNOWN\r\n" +
		"     SUM(5, 6); \r\n" +
		"#else\r\n" +
		"  SUM(7, 8);\r\n" +
		"#endif\r\n" +
		"    /* text\r\n" +
		"   do not indent */\r\n" +
		" return __LINE__\r\n" +
		"}"
	expect(t, input, strings.NewReplacer("returnable(\r", "    returnable(\r", " return __LINE__", "    return __LINE__").Replace(input), Options{Braces: SpaceBraces})
	const afterInclude = "#include <custom>\r\npublic demo(){\r\nreturn 1\r\n}\r\n"
	expect(t, afterInclude, afterInclude, Options{Braces: SpaceBraces})
	const malformed = "public demo(\n{\nnoisy\n"
	expect(t, malformed, malformed, Options{Braces: SpaceBraces})
	const strict = "public demo() {\nreturn __LINE__\n}\n"
	expect(t, strict, strict, Options{Parse: syntax.ParseOptions{StrictSemicolons: true}})
}

func TestFormattingPreservesStockImage(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("optional pinned Linux stock reference")
	}
	ref := os.Getenv("AMXX_REFERENCE")
	if ref == "" {
		t.Skip("set AMXX_REFERENCE to the pinned stock compiler")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "test.sma")
	compile := func(data []byte) []byte {
		t.Helper()
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
		output := filepath.Join(dir, "test.amxx")
		_ = os.Remove(output)
		cmd := exec.Command(ref, file, "-o"+output, "-d1")
		cmd.Dir = dir
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("stock compiler: %v\n%s", err, log)
		}
		b, err := os.ReadFile(output)
		if err != nil {
			t.Fatalf("no stock artifact: %v\n%s", err, log)
		}
		return b
	}
	const sample = `public demo(n){
new packed[4]
packed{0} = 'a'
if(n){
return __LINE__ + packed{0}
}
return 0
}
`
	fmt, err := Format("test.sma", []byte(sample), Options{Width: 2, Braces: SpaceBraces})
	if err != nil || len(fmt.Edits) == 0 {
		t.Fatalf("no formatting: %+v, %v", fmt, err)
	}
	if !bytes.Equal(compile([]byte(sample)), compile(fmt.Source)) {
		t.Fatal("stock bytecode/container changed after formatting")
	}
}

func expect(t *testing.T, input, want string, opts Options) {
	t.Helper()
	r, err := Format("test.sma", []byte(input), opts)
	if err != nil || r.Withheld || string(r.Source) != want {
		t.Fatalf("Format(): error=%v, withheld=%v, got:\n%q\nwant:\n%q", err, r.Withheld, r.Source, want)
	}
	var emitted []byte
	at := 0
	for _, e := range r.Edits {
		if e.Start < at || !horizontalOnly([]byte(input[e.Start:e.End])) || !horizontalOnly([]byte(e.Text)) {
			t.Fatalf("unverified edit: %+v", e)
		}
		emitted = append(emitted, input[at:e.Start]...)
		emitted = append(emitted, e.Text...)
		at = e.End
	}
	emitted = append(emitted, input[at:]...)
	if !bytes.Equal(emitted, r.Source) {
		t.Fatal("source differs outside reported edits")
	}
	twice, err := Format("test.sma", r.Source, opts)
	if err != nil || !bytes.Equal(twice.Source, r.Source) || len(twice.Edits) != 0 {
		t.Fatalf("not idempotent: %v, %q", err, twice.Source)
	}
}

func FuzzFormatIdempotent(f *testing.F) {
	f.Add([]byte("public f(){\nif(1) {\nreturn\n}\n}\n"))
	f.Add([]byte("#if X\n \x00\n#else\npublic f() {}\n#endif\n"))
	f.Add([]byte("enum E{\r\n  A,\rB\r}\n"))
	f.Fuzz(func(t *testing.T, source []byte) {
		if len(source) > 8192 {
			t.Skip()
		}
		opts := Options{Indent: Tabs, Braces: SpaceBraces}
		r, err := Format("test.sma", source, opts)
		if err != nil {
			t.Fatal(err)
		}
		second, err := Format("test.sma", r.Source, opts)
		if err != nil || !bytes.Equal(r.Source, second.Source) {
			t.Fatalf("not idempotent: %q -> %q -> %q (%v)", source, r.Source, second.Source, err)
		}
		if !equivalent(syntax.Parse("test.sma", source, opts.Parse), syntax.Parse("test.sma", r.Source, opts.Parse)) {
			t.Fatal("physical lines, raw tokens, or CST changed")
		}
	})
}
