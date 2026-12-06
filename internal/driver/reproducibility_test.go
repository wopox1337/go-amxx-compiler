package driver

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const reproducibilitySource = `#include <helper>

public run() {
	log_text(__DATE__);
	log_text(__TIME__);
	log_text(__FILE__);
	log_text(__BINARY__);
	from_include();
}
`

func TestReproducibleArtifactsAcrossCheckouts(t *testing.T) {
	first := writeReproFixture(t)
	second := writeReproFixture(t)
	readArtifact := func(dir, epoch, mode string, mapPaths bool) []byte {
		t.Helper()
		args := []string{"amxxpc", filepath.Join(dir, "plugin.sma"),
			"-i" + filepath.Join(dir, "includes"), "-o" + filepath.Join(dir, "plugin"),
			"--source-date-epoch=" + epoch, "-d2", "-C-"}
		if mapPaths {
			args = append(args, "--file-prefix-map="+dir+"=project")
		}
		ext := ".amxx"
		if mode == "-l" {
			args = append(args, mode)
			ext = ".lst"
		} else if mode == "-a" {
			args = append(args, mode)
			ext = ".asm"
		}
		if mode == "-r" {
			args = append(args, "-r"+filepath.Join(dir, "plugin.xml"))
			ext = ".xml"
		}
		var out, errOut bytes.Buffer
		if code := Run(args, strings.NewReader(""), &out, &errOut); code != 0 {
			t.Fatalf("compiler exited %d: %s%s", code, &out, &errOut)
		}
		data, err := os.ReadFile(filepath.Join(dir, "plugin"+ext))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	plugin := readArtifact(first, "1704164645", "", true)
	other := readArtifact(second, "1704164645", "", true)
	if !bytes.Equal(plugin, other) {
		t.Fatal("packaged debug builds of identical projects in different directories differ")
	}
	if bytes.Equal(plugin, readArtifact(first, "1704164646", "", true)) {
		t.Fatal("changing the timestamp did not change __TIME__")
	}
	image := unpackReproFixture(t, plugin)
	for _, s := range []string{"01/02/2024", "03:04:05", "project/plugin.sma", "project/plugin.amx", "project/includes/helper.inc"} {
		if !bytes.Contains(image, reproCells(s)) {
			t.Errorf("missing Pawn string literal %q", s)
		}
	}
	for _, name := range []string{"project/plugin.sma", "project/includes/helper.inc"} {
		if !bytes.Contains(image, []byte(name+"\x00")) {
			t.Errorf("missing mapped debug filename %q", name)
		}
	}
	if bytes.Contains(image, []byte(first)) {
		t.Fatal("mapped build leaks its checkout path")
	}
	unmapped := unpackReproFixture(t, readArtifact(first, "1704164645", "", false))
	if !bytes.Contains(unmapped, []byte(filepath.Join(first, "plugin.sma")+"\x00")) ||
		!bytes.Contains(unmapped, reproCells("plugin.sma")) {
		t.Fatal("timestamp option changed legacy path handling")
	}

	for _, mode := range []string{"-l", "-a", "-r"} {
		t.Run(mode, func(t *testing.T) {
			a := readArtifact(first, "1704164645", mode, true)
			b := readArtifact(second, "1704164645", mode, true)
			if !bytes.Equal(a, b) {
				t.Fatal("text artifacts differ across checkout roots")
			}
			if bytes.Contains(a, []byte(first)) {
				t.Fatal("text artifact leaks its checkout path")
			}
		})
	}
}

func TestReproducibleWASIArtifact(t *testing.T) {
	wasm := os.Getenv("AMXX_WASI_BINARY")
	launcher := os.Getenv("AMXX_WASI_LAUNCHER")
	if wasm == "" || launcher == "" {
		t.Skip("set AMXX_WASI_BINARY and AMXX_WASI_LAUNCHER to compare WASI and native artifacts")
	}
	t.Setenv("SOURCE_DATE_EPOCH", "1704164645")
	first, second := writeReproFixture(t), writeReproFixture(t)
	node := exec.Command("node", "--no-warnings", launcher, wasm,
		"/plugin.sma", "-i/includes", "-o/plugin", "-d2", "--file-prefix-map=/=project")
	node.Dir = second
	if out, err := node.CombinedOutput(); err != nil {
		t.Fatalf("WASI compiler: %v\n%s", err, out)
	}
	args := []string{"amxxpc", filepath.Join(first, "plugin.sma"), "-i" + filepath.Join(first, "includes"),
		"-o" + filepath.Join(first, "plugin"), "-d2", "--file-prefix-map=" + first + "=project"}
	var out bytes.Buffer
	if code := Run(args, strings.NewReader(""), &out, &out); code != 0 {
		t.Fatalf("native compiler exited %d: %s", code, &out)
	}
	native, err := os.ReadFile(filepath.Join(first, "plugin.amxx"))
	if err != nil {
		t.Fatal(err)
	}
	wasi, err := os.ReadFile(filepath.Join(second, "plugin.amxx"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(native, wasi) {
		t.Fatal("packaged debug builds of identical projects differ between native and WASI")
	}
}

func writeReproFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "includes"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, source := range map[string]string{
		"plugin.sma":          reproducibilitySource,
		"includes/helper.inc": "native log_text(const text[]);\nstock from_include() { log_text(__FILE__); }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func unpackReproFixture(t *testing.T, data []byte) []byte {
	t.Helper()
	// AMXX's single-image container has a 24-byte header.
	reader, err := zlib.NewReader(bytes.NewReader(data[24:]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	result, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func reproCells(text string) []byte {
	var result []byte
	for _, c := range []byte(text + "\x00") {
		result = binary.LittleEndian.AppendUint32(result, uint32(c))
	}
	return result
}

func TestReproducibilityArguments(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "1704164645")
	argv := []string{"amxxpc", "test.sma", "--file-prefix-map=.=source"}
	pawnArgs, options, err := reproducibilityArguments(argv)
	if err != nil || len(pawnArgs) != 2 || options.Timestamp.Unix() != 1704164645 ||
		len(options.Paths) != 1 || options.Paths[0].To != "source" {
		t.Fatalf("option parsing returned %v, %+v, %v", pawnArgs, options, err)
	}
	t.Setenv("SOURCE_DATE_EPOCH", "invalid")
	_, options, err = reproducibilityArguments(append(argv, "--source-date-epoch=0"))
	if err != nil || options.Timestamp.Unix() != 0 {
		t.Fatalf("flag must override environment, even if invalid: %+v, %v", options, err)
	}
	if _, _, err := reproducibilityArguments(argv); err == nil {
		t.Fatal("ignored invalid environment epoch")
	}
	for _, arg := range []string{"--source-date-epoch", "--source-date-epoch=-1", "--source-date-epoch=253402300800", "--file-prefix-map", "--file-prefix-map=a", "--file-prefix-map==b"} {
		if _, _, err := reproducibilityArguments(append(argv, "--source-date-epoch=0", arg)); err == nil {
			t.Errorf("accepted %q", arg)
		}
	}
}
