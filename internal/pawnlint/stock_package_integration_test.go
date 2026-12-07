package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifiedPlaygroundPackageBindings(t *testing.T) {
	dir, sdkPath := os.Getenv("PAWN_PLAYGROUND_PACKAGES"), os.Getenv("AMXX_METADATA_SDK_GZIP")
	if dir == "" || sdkPath == "" {
		t.Skip("set PAWN_PLAYGROUND_PACKAGES and AMXX_METADATA_SDK_GZIP to the pinned Playground assets")
	}
	f, err := os.Open(sdkPath)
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
	roots := []struct{ id, entry string }{
		{"reapi", "reapi"}, {"amxxeasyhttp", "easy_http"},
		{"addtofullpack-manager", "addtofullpack_manager"}, {"weaponmod", "hl_wpnmod"},
		{"environmentvariables", "EnvironmentVariables"},
	}
	for _, spec := range roots {
		raw, err := os.ReadFile(filepath.Join(dir, spec.id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var pack struct {
			Files []struct{ Name, Source string }
		}
		if err := json.Unmarshal(raw, &pack); err != nil {
			t.Fatal(err)
		}
		for _, file := range pack.Files {
			headers[file.Name] = file.Source
		}
	}
	engine := configured(t, "{\"rules\":{\"amxx.literal-format\":\"error\"}}")
	preamble := "#include <amxmodx>\n"
	check := func(t *testing.T, preamble, mutate string, want int) {
		sdk := &StockIncludes{
			SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, NoLocalShadows: true,
			ReadResolved: func(name string) ([]byte, bool) {
				source, ok := headers[name]
				if name == mutate {
					source += "\n// replacement\n"
				}
				return []byte(source), ok
			},
		}
		input := preamble + "public plugin_init() { server_print(\"%s\"); }\n"
		got, err := engine.Analyze(File{Path: "plugin.sma", Source: []byte(input), StockIncludes: sdk})
		if err != nil || len(got) != want || want != 0 && !strings.Contains(got[0].Message, "server_print") {
			t.Fatalf("findings=%+v err=%v", got, err)
		}
	}
	var all strings.Builder
	all.WriteString(preamble)
	for _, spec := range roots {
		angle := "#include <" + spec.entry + ">\n"
		all.WriteString(angle)
		t.Run(spec.id+"/angle", func(t *testing.T) { check(t, preamble+angle, "", 1) })
		t.Run(spec.id+"/bare", func(t *testing.T) { check(t, preamble+"#include "+spec.entry+"\n", "", 1) })
		t.Run(spec.id+"/quoted", func(t *testing.T) { check(t, preamble+"#include \""+spec.entry+".inc\"\n", "", 1) })
		t.Run(spec.id+"/tampered", func(t *testing.T) { check(t, preamble+angle, spec.entry+".inc", 0) })
	}
	t.Run("all", func(t *testing.T) { check(t, all.String(), "", 1) })
	t.Run("unknown late in preamble", func(t *testing.T) { check(t, preamble+"#include custom\n", "", 0) })
}
