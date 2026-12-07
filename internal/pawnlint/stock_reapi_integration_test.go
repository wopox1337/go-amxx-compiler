package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPinnedReAPIMixedFormat(t *testing.T) {
	path, reapiPath := os.Getenv("AMXX_METADATA_SDK_GZIP"), os.Getenv("PAWN_REAPI_BUNDLE")
	if path == "" || reapiPath == "" {
		t.Skip("stock AMXX and ReAPI 5.29.0.358 fixtures required")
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
	bundle, err := os.ReadFile(reapiPath)
	if err != nil {
		t.Fatal(err)
	}
	var pack struct {
		Files []struct{ Name, Source string }
	}
	if err := json.Unmarshal(bundle, &pack); err != nil {
		t.Fatal(err)
	}
	for _, file := range pack.Files {
		headers[file.Name] = file.Source
	}
	if len(pack.Files) != 10 {
		t.Fatalf("unexpected ReAPI package size: %d", len(pack.Files))
	}
	root := "#include <amxmodx>\n#include <reapi>\npublic plugin_init() { server_print(\"is_rehlds=%i\", is_rehlds()); server_print(\"is_rehlds=%s\"); }\n"
	engine := configured(t, `{"rules":{"amxx.literal-format":"error"}}`)
	for _, tc := range []struct {
		name, source, alter string
		want                int
		local               bool
	}{
		{"reported Playground case", root, "", 1, false},
		{"provided argument", strings.Replace(root, "is_rehlds=%s\"", "is_rehlds=%s\", \"yes\"", 1), "", 0, false},
		{"changed package header", root, "reapi_engine_const.inc", 0, false},
		{"unknown package", strings.Replace(root, "<reapi>", "<custom>", 1), "", 0, false},
		{"unverified root macro", "#define server_print notify\n" + root, "", 0, false},
		{"bare include", strings.Replace(root, "<reapi>", "reapi", 1), "", 1, true},
		{"quoted include", strings.Replace(root, "<reapi>", "\"reapi.inc\"", 1), "", 1, true},
		{"bare without caller proof", strings.Replace(root, "<reapi>", "reapi", 1), "", 0, false},
		{"quoted without caller proof", strings.Replace(root, "<reapi>", "\"reapi.inc\"", 1), "", 0, false},
		{"bare split operand", strings.Replace(root, "<reapi>", "rea pi", 1), "", 0, true},
		{"bare tampered dependency", strings.Replace(root, "<reapi>", "reapi", 1), "reapi_engine_const.inc", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sdk := &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, NoLocalShadows: tc.local, ReadResolved: func(name string) ([]byte, bool) {
				data, ok := headers[name]
				if name == tc.alter {
					data += " "
				}
				return []byte(data), ok
			}}
			findings, err := engine.Analyze(File{Path: "plugin.sma", Source: []byte(tc.source), StockIncludes: sdk})
			if err != nil || len(findings) != tc.want {
				t.Fatalf("%+v, %v", findings, err)
			}
			if tc.want == 1 && (findings[0].Rule != "amxx.literal-format" || findings[0].Start.Line != 3 || !strings.Contains(findings[0].Message, "server_print")) {
				t.Fatalf("unexpected format finding: %+v", findings[0])
			}
		})
	}
}
