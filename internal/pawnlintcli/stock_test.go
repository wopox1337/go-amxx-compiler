package pawnlintcli

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const stockConfig = `{
  "rules":{
    "amxx.missing-literal-callback":"warning",
    "amxx.deprecated-native":"warning"
  }
}`
const stockSource = `#include <amxmodx>
public plugin_init() {
    new digest[34];
    md5("input", digest);
    set_task(1.0, "RoundTimre");
}
`

func TestStockIncludeFlagIsExplicit(t *testing.T) {
	root, sdk := t.TempDir(), t.TempDir()
	put(t, root, "lint.json", stockConfig)
	put(t, root, "main.sma", stockSource)
	put(t, sdk, "amxmodx.inc", "native set_task(Float:delay, callback[]);\n")
	base := []string{"-root", root, "-config", "lint.json"}
	if code, out, stderr := invoke(t, "", append(base, "main.sma")...); code != 0 || out != "" || stderr != "" {
		t.Fatalf("no stock flag: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
	}
	if runtime.GOOS == "wasip1" {
		if code, out, stderr := invoke(t, "", append(base, "-stock-amxx-include", sdk, "main.sma")...); code != 2 || out != "" || !strings.Contains(stderr, "unavailable on WASI") {
			t.Fatalf("WASI stock flag: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
		}
		return
	}
	if code, out, stderr := invoke(t, "", append(base, "-stock-amxx-include", filepath.Join(sdk, "missing"), "main.sma")...); code != 2 || out != "" || !strings.Contains(stderr, "--stock-amxx-include") {
		t.Fatalf("invalid SDK directory: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
	}
	if code, out, stderr := invoke(t, "", append(base, "-stock-amxx-include", sdk, "main.sma")...); code != 0 || out != "" || stderr != "" {
		t.Fatalf("unverified local bytes: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
	}
}

func TestStockIncludeFlagWithPinnedSDK(t *testing.T) {
	path := os.Getenv("AMXX_METADATA_SDK_GZIP")
	if path == "" || runtime.GOOS == "wasip1" {
		t.Skip("set AMXX_METADATA_SDK_GZIP to the pinned stock Playground archive on native Go")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var headers map[string]string
	if err := json.NewDecoder(z).Decode(&headers); err != nil {
		t.Fatal(err)
	}
	root, sdk := t.TempDir(), t.TempDir()
	for name, content := range headers {
		if filepath.Base(name) != name || filepath.Ext(name) != ".inc" {
			t.Fatalf("unexpected fixture path %q", name)
		}
		put(t, sdk, name, content)
	}
	put(t, root, "lint.json", stockConfig)
	put(t, root, "main.sma", stockSource)
	base := []string{"-root", root, "-stock-amxx-include", sdk}
	if code, out, stderr := invoke(t, "", append(base, "main.sma")...); code != 0 || out != "" || stderr != "" {
		t.Fatalf("flag must not enable rules: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
	}
	base = append(base, "-config", "lint.json")
	for _, input := range []struct{ path, stdin string }{{"main.sma", ""}, {"-", stockSource}} {
		code, out, stderr := invoke(t, input.stdin, append(base, input.path)...)
		if code != 1 || stderr != "" || strings.Count(out, "\n") != 2 ||
			!strings.Contains(out, "amxx.deprecated-native") || !strings.Contains(out, "hash_string") ||
			!strings.Contains(out, "amxx.missing-literal-callback") || !strings.Contains(out, "RoundTimre") {
			t.Fatalf("stock %q: exit=%d, stdout=%q, stderr=%q", input.path, code, out, stderr)
		}
	}
	// A transitively loaded include can add or change declarations. A single
	// byte change must disable the whole proof, not silently use shipped bytes.
	put(t, sdk, "core.inc", headers["core.inc"]+" ")
	if code, out, stderr := invoke(t, "", append(base, "main.sma")...); code != 0 || out != "" || stderr != "" {
		t.Fatalf("changed transitive SDK header: exit=%d, stdout=%q, stderr=%q", code, out, stderr)
	}
}
