package compat

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/identity"
)

const source = `#include "numbers.inc"
native log_amx(const message[], any:...);
new g_Data[] = { ITEM(1), ITEM(2), ITEM(3) };
public plugin_init() {
    new total;
    for (new i = 0; i < sizeof g_Data; i++) {
        total += g_Data[i];
    }
    log_amx("total = %d", total);
    return total;
}
`

func TestCompiler(t *testing.T) {
	goCompiler := buildCompiler(t)
	reference := os.Getenv("AMXX_REFERENCE")
	if reference != "" {
		reference = absolute(t, reference)
	}
	for _, tc := range []struct {
		name, input string
		options     []string
		exit        int
		artifact    string
		diagnostic  string
	}{
		{name: "default", input: source, exit: 0, artifact: "result.amxx", diagnostic: "Done."},
		{name: "no debug", input: source, options: []string{"-d0"}, exit: 0, artifact: "result.amxx"},
		{name: "bounds checks", input: source, options: []string{"-d1"}, exit: 0, artifact: "result.amxx"},
		{name: "cross reference", input: source, options: []string{"-rresult.xml"}, exit: 0, artifact: "result.xml"},
		{name: "unoptimized", input: source, options: []string{"-d3"}, exit: 0, artifact: "result.amxx"},
		{name: "compact", input: source, options: []string{"-C+"}, exit: 0, artifact: "result.amxx"},
		{name: "assembly", input: source, options: []string{"-a"}, exit: 0, artifact: "result.asm", diagnostic: "Done."},
		{name: "listing", input: source, options: []string{"-l"}, exit: 0, artifact: "result.lst", diagnostic: "Done."},
		{name: "error", input: "#include <missing_header>\n", exit: 1, diagnostic: "fatal error 100"},
		{name: "error log", input: "#include <missing_header>\n", options: []string{"-eresult.err"}, exit: 1, artifact: "result.err"},
		{name: "warning", input: "public fn() {\n    new unused;\n    return 0;\n}\n", exit: 0, artifact: "result.amxx", diagnostic: "warning 203"},
		{name: "warnings as errors", input: "public fn() {\n    new unused;\n    return 0;\n}\n", options: []string{"-E"}, exit: 1, diagnostic: "error 203"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "source.sma"), tc.input)
			writeFile(t, filepath.Join(dir, "numbers.inc"), "#define ITEM(%1) ((%1) + 10)\n")
			args := append([]string{"source.sma", "-oresult"}, tc.options...)
			got := runCompiler(t, goCompiler, dir, args)
			if got.exit != tc.exit || !strings.Contains(got.stdout, tc.diagnostic) {
				t.Fatalf("exit %d, want %d and %q in output\n%s", got.exit, tc.exit, tc.diagnostic, got.stdout)
			}
			if tc.artifact != "" && len(got.files[tc.artifact]) == 0 {
				t.Fatalf("missing %s", tc.artifact)
			}
			if reference != "" {
				want := runCompiler(t, reference, dir, args)
				if tc.exit != 0 || tc.name == "assembly" || tc.name == "listing" {
					// The original wrapper looked for an AMX image even when the
					// engine had failed or produced a text artifact.
					const wrapperError = "Could not locate output file result.amx (compile failed)."
					for _, eol := range []string{"\r\n", "\n"} {
						if message, found := strings.CutSuffix(want.stdout, wrapperError+eol); found {
							want.stdout = message
							if tc.exit == 0 {
								want.stdout += "Done." + eol
								want.exit = 0
							}
							break
						}
					}
				}
				compare(t, got, want)
			}
		})
	}
}

func TestCompilerOutputPaths(t *testing.T) {
	compiler := buildCompiler(t)
	for _, tc := range []struct {
		name    string
		options []string
		want    string
	}{
		{"multi-dot source", nil, "plugin.v2.amxx"},
		{"equal sign", []string{"-o=output files/plugin.v3.amxx"}, "output files/plugin.v3.amxx"},
		{"colon", []string{"-o:output files/plugin.v3.amxx"}, "output files/plugin.v3.amxx"},
		{"assembly", []string{"-a", "-o=output files/plugin.v3.asm"}, "output files/plugin.v3.asm"},
		{"listing", []string{"-l", "-o:output files/plugin.v3.lst"}, "output files/plugin.v3.lst"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "output files"), 0o700); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(dir, "plugin.v2.sma"), "public plugin_init() { return 42; }\n")
			got := runCompiler(t, compiler, dir, append([]string{"plugin.v2.sma"}, tc.options...))
			if got.exit != 0 || !strings.Contains(got.stdout, "Done.") {
				t.Fatalf("exit %d, want success\n%s", got.exit, got.stdout)
			}
			path := filepath.Join(dir, filepath.FromSlash(tc.want))
			data, err := os.ReadFile(path)
			if err != nil || len(data) == 0 {
				t.Fatalf("missing or empty artifact %s: %v", tc.want, err)
			}
			if filepath.Ext(path) == ".amxx" {
				decodePlugin(t, data)
			}
		})
	}
}

func TestDiagnosticFormats(t *testing.T) {
	compiler := buildCompiler(t)
	for _, tc := range []struct {
		name, text, format, severity string
		options                      []string
		code, exit                   int
	}{
		{"rich error", "public plugin_init() {\n    return missing_name;\n}\n", "rich", "error", nil, 17, 1},
		{"JSON error", "public plugin_init() {\n    return missing_name;\n}\n", "json", "error", nil, 17, 1},
		{"JSON warning", "public plugin_init() {\n    new unused;\n    return 0;\n}\n", "json", "warning", nil, 203, 0},
		{"JSON promoted warning", "public plugin_init() {\n    new unused;\n    return 0;\n}\n", "json", "error", []string{"-E"}, 203, 1},
		{"JSON error log", "#include <missing_header>\n", "json", "fatal error", []string{"-eerrors.log"}, 100, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "source.sma"), tc.text)
			args := append([]string{"source.sma", "-oresult", "--diagnostics=" + tc.format}, tc.options...)
			cmd := exec.CommandContext(t.Context(), compiler, args...)
			cmd.Dir = dir
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if tc.exit == 0 && err != nil || tc.exit != 0 &&
				(cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit) {
				t.Fatalf("exit error %v, want status %d\nstdout: %s\nstderr: %s", err, tc.exit, &stdout, &stderr)
			}
			if tc.format == "rich" {
				for _, part := range []string{"source.sma:2: error 017", "2 |     return missing_name;", "help: Check the spelling and scope"} {
					if !strings.Contains(stdout.String(), part) {
						t.Errorf("missing %q in %s", part, &stdout)
					}
				}
				return
			}
			var diagnostic struct {
				Code                          int
				Line                          int
				Severity, Message, File, Help string
			}
			if err := json.Unmarshal(stdout.Bytes(), &diagnostic); err != nil {
				t.Fatalf("stdout is not a JSON diagnostic: %v\n%s", err, &stdout)
			}
			if diagnostic.Code != tc.code || diagnostic.Severity != tc.severity || diagnostic.Line <= 0 ||
				filepath.Base(diagnostic.File) != "source.sma" || diagnostic.Message == "" || diagnostic.Help == "" {
				t.Fatalf("unexpected diagnostic %+v", diagnostic)
			}
			if !strings.Contains(stderr.String(), identity.Name) {
				t.Errorf("missing compiler banner on stderr: %s", &stderr)
			}
			if tc.code == 100 {
				data, err := os.ReadFile(filepath.Join(dir, "errors.log"))
				if err != nil || !bytes.Contains(data, []byte("fatal error 100")) {
					t.Errorf("missing legacy error log: %s, %v", data, err)
				}
			}
		})
	}
}

func TestPawnRegression(t *testing.T) {
	compiler := buildCompiler(t)
	cases := []struct {
		name, text, diagnostic string
		exit                   int
	}{
		{
			name: "local constant shadows global",
			text: `const Limit = 11;
public pawn_shadow() {
    const Limit = 29;
    return Limit;
}
public pawn_global() { return Limit; }
`,
		},
		{
			name: "loop with an intentional constant condition",
			text: `public pawn_loop(value) {
    while (true) {
        if (value <= 0) {
            break;
        }
        value--;
    }
    return value;
}
`,
		},
		{
			name: "redundant conditional still warns",
			text: `public pawn_condition() {
    if (true) {
        return 1;
    }
    return 0;
}
`,
			diagnostic: "error 206",
			exit:       1,
		},
		{
			name: "unused pragma accepts enum members",
			text: `enum _:Fields {
    UNUSED_ENUM_FIELD,
    USED_ENUM_FIELD
}
#pragma unused UNUSED_ENUM_FIELD
public pawn_usage() { return USED_ENUM_FIELD; }
`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "source.sma"), tc.text)
			got := runCompiler(t, compiler, dir, []string{"source.sma", "-oresult", "-E"})
			if got.exit != tc.exit || !strings.Contains(got.stdout, tc.diagnostic) {
				t.Fatalf("exit %d, want %d and %q\n%s", got.exit, tc.exit, tc.diagnostic, got.stdout)
			}
			if _, present := got.files["result.amxx"]; present != (tc.exit == 0) {
				t.Fatalf("artifact presence %v with exit %d", present, tc.exit)
			}
		})
	}
}

func TestWarningPragmas(t *testing.T) {
	compiler := buildCompiler(t)
	const withScopes = `public before() { new first_warning; return 0; }
#pragma warning push
#pragma warning disable 203
public first_scope() { new first_suppressed; return 0; }
#pragma warning push
#pragma warning enable 203
public second_scope() { new second_warning; return 0; }
#pragma warning pop
public after_nested_scope() { new second_suppressed; return 0; }
#pragma warning pop
public after() { new last_warning; return 0; }
#pragma warning disable 203
public after_disable() { new last_suppressed; return 0; }
`
	t.Run("local scopes and pass reset", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "source.sma"), withScopes)
		got := runCompiler(t, compiler, dir, []string{"source.sma", "-oresult"})
		if got.exit != 0 || strings.Count(got.stdout, "warning 203") != 3 || strings.Contains(got.stdout, "suppressed") {
			t.Fatalf("expected warnings from three unsuppressed declarations\n%s", got.stdout)
		}
		for _, name := range []string{"first_warning", "second_warning", "last_warning"} {
			if !strings.Contains(got.stdout, strconv.Quote(name)) {
				t.Errorf("missing warning for %s", name)
			}
		}
	})
	t.Run("restores command-line defaults", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "source.sma"), withScopes)
		got := runCompiler(t, compiler, dir, []string{"source.sma", "-oresult", "-w203"})
		if got.exit != 0 || strings.Count(got.stdout, "warning 203") != 1 ||
			!strings.Contains(got.stdout, `"second_warning"`) {
			t.Fatalf("expected only the explicitly enabled warning\n%s", got.stdout)
		}
	})
	for _, directive := range []string{"pop", "disable 17", "enable invalid", "unknown 203"} {
		t.Run(directive, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "source.sma"), "#pragma warning "+directive+"\npublic init() { return 0; }\n")
			got := runCompiler(t, compiler, dir, []string{"source.sma", "-oresult"})
			if got.exit != 1 || !strings.Contains(got.stdout, "error 089: invalid #pragma warning") {
				t.Fatalf("expected invalid pragma diagnostic\n%s", got.stdout)
			}
		})
	}
}

func TestRuntimeProbeArtifacts(t *testing.T) {
	compiler := buildCompiler(t)
	source, err := os.ReadFile(filepath.Join("testdata", "vm_probe.sma"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"-d0", "-d1", "-d2", "-d3", "-C+"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "source.sma"), string(source))
			got := runCompiler(t, compiler, dir, []string{"source.sma", "-oresult", "-E", mode})
			if got.exit != 0 {
				t.Fatalf("exit %d, want success\n%s", got.exit, got.stdout)
			}
			_, image := decodePlugin(t, got.files["result.amxx"])
			flags := binary.LittleEndian.Uint16(image[8:10])
			if flags&2 != 0 {
				if end := debugEnd(t, image); end != len(image) {
					t.Errorf("debug records end at %d, image has %d bytes", end, len(image))
				}
			} else if mode == "-d2" || mode == "-d3" {
				t.Error("missing debug tables")
			}
		})
	}
}

func TestIncludeBesideExecutable(t *testing.T) {
	binaryPath := buildCompiler(t)
	root := t.TempDir()
	include := filepath.Join(root, "include")
	if err := os.Mkdir(include, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(include, "fixture.inc"), "#define BASE 100\n")
	executable := filepath.Join(root, filepath.Base(binaryPath))
	binaryData, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executable, binaryData, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "source.sma"), "#include <fixture>\npublic fn() {\n    return BASE;\n}\n")
	result := runCompiler(t, executable, dir, []string{"source.sma", "-oresult"})
	if result.exit != 0 || len(result.files["result.amxx"]) == 0 {
		t.Fatalf("compiler could not find include files beside the executable: %s", result.stdout)
	}
}

func TestUpstreamCorpus(t *testing.T) {
	reference, upstream := os.Getenv("AMXX_REFERENCE"), os.Getenv("AMXX_UPSTREAM")
	if reference == "" || upstream == "" {
		t.Skip("set AMXX_REFERENCE and AMXX_UPSTREAM to run the upstream corpus")
	}
	reference, upstream = absolute(t, reference), absolute(t, upstream)
	goCompiler := buildCompiler(t)

	var sources []string
	for _, glob := range []string{"*.sma", "*/*.sma"} {
		matches, err := filepath.Glob(filepath.Join(upstream, "plugins", glob))
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, matches...)
	}
	if len(sources) == 0 {
		t.Fatal("no upstream scripts found")
	}
	sort.Strings(sources)
	for _, filename := range sources {
		name := strings.TrimPrefix(filename, filepath.Join(upstream, "plugins")+string(os.PathSeparator))
		for _, mode := range []string{"-d0", "-d2", "-d3", "-C+"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				args := []string{filename, mode, "-i" + filepath.Join(upstream, "plugins", "include"), "-oresult"}
				want := runCompiler(t, reference, dir, args)
				got := runCompiler(t, goCompiler, dir, args)
				compare(t, got, want)
			})
		}
	}
}

type result struct {
	exit   int
	stdout string
	files  map[string][]byte
}

func runCompiler(t *testing.T, compiler, dir string, args []string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, compiler, args...)
	cmd.Dir = dir
	// The native reference loads its compiler shared library at startup.
	libraryDir := filepath.Dir(compiler)
	cmd.Env = append(os.Environ(), "DYLD_LIBRARY_PATH="+libraryDir, "LD_LIBRARY_PATH="+libraryDir)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s %v: %v\n%s", compiler, args, ctx.Err(), out)
	}
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
			if code < 0 {
				// On Unix, -1 loses the signal from the process status.
				// Continue collecting artifacts for the differential report.
				t.Errorf("%s %q: abnormal compiler termination: %s", compiler, args, exit.ProcessState)
			}
		} else {
			t.Fatal(err)
		}
	}
	artifacts, err := filepath.Glob(filepath.Join(dir, "result.*"))
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(artifacts))
	for _, filename := range artifacts {
		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Base(filename)] = data
		if err := os.Remove(filename); err != nil {
			t.Fatal(err)
		}
	}
	return result{code, string(out), files}
}

func compare(t *testing.T, got, want result) {
	t.Helper()
	if got.exit != want.exit {
		t.Errorf("exit %d, want %d", got.exit, want.exit)
	}
	if stripGoBanner(got.stdout) != want.stdout {
		t.Errorf("output\ngot:\n%s\nwant:\n%s", got.stdout, want.stdout)
	}
	for name, expected := range want.files {
		actual, ok := got.files[name]
		if !ok {
			t.Errorf("missing artifact %s", name)
			continue
		}
		if filepath.Ext(name) == ".amxx" {
			actualMeta, actualImage := decodePlugin(t, actual)
			expectedMeta, expectedImage := decodePlugin(t, expected)
			if !bytes.Equal(actualMeta[4:], expectedMeta[4:]) {
				t.Errorf("AMXX memory size %v, want %v", actualMeta[4:], expectedMeta[4:])
			}
			if bytes.Equal(actualImage, expectedImage) && !bytes.Equal(actual, expected) {
				t.Errorf("%s differs byte-for-byte despite identical input to zlib", name)
			}
			if debugEnd(t, actualImage) != len(actualImage) {
				t.Error("unexpected bytes after the last AMX debug record")
			}
			actual, expected = actualImage, expectedImage
			if end := debugEnd(t, expectedImage); end < len(expectedImage) {
				expected = bytes.Clone(expectedImage[:end])
				start := int(binary.LittleEndian.Uint32(expected))
				binary.LittleEndian.PutUint32(expected[start:], uint32(end-start))
			}
		}
		if !bytes.Equal(actual, expected) {
			n := min(len(actual), len(expected))
			offset := 0
			for offset < n && actual[offset] == expected[offset] {
				offset++
			}
			t.Errorf("%s differs at byte %d (got %d bytes, want %d)", name, offset, len(actual), len(expected))
		}
	}
	for name := range got.files {
		if _, ok := want.files[name]; !ok {
			t.Errorf("unexpected artifact %s", name)
		}
	}
}

// The diagnostics retain upstream wording. The only branding delta is in the
// front matter with the Go port attribution.
func stripGoBanner(output string) string {
	for _, eol := range []string{"\r\n", "\n"} {
		brand := identity.Copyright + eol + identity.Port + eol
		if i := strings.Index(output, brand); i >= 0 {
			return output[:i] + output[i+len(brand):]
		}
	}
	return output
}

func decodePlugin(t *testing.T, data []byte) ([8]byte, []byte) {
	t.Helper()
	const headerSize = 24
	if len(data) < headerSize || string(data[:8]) != "XXMA\x00\x03\x01\x04" ||
		binary.LittleEndian.Uint32(data[20:24]) != headerSize ||
		uint64(binary.LittleEndian.Uint32(data[8:12])) != uint64(len(data)-headerSize) {
		t.Fatal("invalid 32-bit AMXX container")
	}
	reader, err := zlib.NewReader(bytes.NewReader(data[headerSize:]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	image, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if uint64(binary.LittleEndian.Uint32(data[12:16])) != uint64(len(image)) {
		t.Fatal("AMXX header and decompressed image disagree on image size")
	}
	return [8]byte(data[12:20]), image
}

// debugEnd locates the last actual debug record. The original C++ wrapper
// includes trailing bytes from an oversized read of the debug section.
func debugEnd(t *testing.T, image []byte) int {
	t.Helper()
	fail := func() { t.Fatal("invalid AMX debug records") }
	u16 := binary.LittleEndian.Uint16
	u32 := binary.LittleEndian.Uint32
	if len(image) < 56 || u16(image[4:]) != 0xf1e0 {
		fail()
	}
	if u16(image[8:])&2 == 0 {
		return len(image)
	}
	start := int(u32(image))
	if start < 56 || start > len(image)-22 || u16(image[start+4:]) != 0xf1ef {
		fail()
	}
	header, offset := image[start:start+22], start+22

	skip := func(n int) {
		offset += n
		if offset > len(image) {
			fail()
		}
	}
	skipName := func() {
		n := bytes.IndexByte(image[offset:], 0)
		if n < 0 {
			fail()
		}
		skip(n + 1)
	}

	for range u16(header[10:]) {
		skip(4)
		skipName()
	}
	skip(8 * int(u16(header[12:])))
	for range u16(header[14:]) {
		skip(18)
		dimensions := int(u16(image[offset-2:]))
		skipName()
		skip(6 * dimensions)
	}
	for i, size := range []int{2, 6, 4} {
		for range u16(header[16+i*2:]) {
			skip(size)
			skipName()
		}
	}
	return offset
}

func buildCompiler(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("AMXX_GO_COMPILER"); path != "" {
		return absolute(t, path)
	}
	path := filepath.Join(t.TempDir(), "amxxpc")
	if strings.EqualFold(filepath.Ext(os.Args[0]), ".exe") {
		path += ".exe"
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", path, "./cmd/amxxpc")
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(fmt.Errorf("build amxxpc: %w\n%s", err, out))
	}
	return path
}

func absolute(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
