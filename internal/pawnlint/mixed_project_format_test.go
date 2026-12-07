package pawnlint

import (
	"strings"
	"testing"
)

func checkMixedProjectFormatContracts(t *testing.T, sdk, altered *StockIncludes) {
	const stock = "#include <amxmodx>\n"
	const loc = "#include \"api/notify.inc\"\n"
	const header = "// pawnlint-format 1 2\nnative notify(const text[], any:...);\n"
	const bad = "public plugin_init() { notify(\"%d\"); server_print(\"%s\"); }\n"
	engine := configured(t, `{"rules":{"amxx.literal-format":"error","amxx.literal-format-type":"error","amxx.missing-literal-callback":"error"}}`)
	noAttestation := *sdk
	noAttestation.NoLocalShadows = false
	modifiedSDK := *altered
	modifiedSDK.NoLocalShadows = true
	for _, tc := range []struct {
		name, source, header string
		sdk                  *StockIncludes
		want                 []string
		alias                bool
	}{
		{"stock then project", stock + loc + bad, header, sdk, []string{`"%d"`, `"%s"`}, false},
		{"project then stock", loc + stock + bad, header, sdk, []string{`"%d"`, `"%s"`}, false},
		{"correct calls", stock + loc + "public plugin_init() { notify(\"%d\", 3); server_print(\"%s\", \"yes\"); }\n", header, sdk, nil, false},
		{"both operand types", stock + loc + "public plugin_init() { notify(\"%d\", \"oops\"); server_print(\"%s\", 3); }\n", header, sdk, []string{`"oops"`, `3`}, false},
		{"does not enable callback rules", stock + loc + "public plugin_init() { set_task(1.0, \"NotDefined\"); }\n", header, sdk, nil, false},
		{"unknown extra", stock + loc + "#include <unknown>\n" + bad, header, sdk, nil, false},
		{"changed transitive stock header", stock + loc + bad, header, &modifiedSDK, nil, false},
		{"duplicate project header", stock + loc + loc + bad, header, sdk, nil, false},
		{"case variant", stock + loc + bad, header, sdk, nil, true},
		{"without shadow attestation", stock + loc + bad, header, &noAttestation, nil, false},
		{"no SDK dependency", loc + bad, header, sdk, []string{`"%d"`}, false},
		{"stock macro may rewrite project declaration", stock + loc + bad, strings.ReplaceAll(header, "notify", "charsmax"), sdk, nil, false},
		{"guard not modeled", stock + loc + bad, "#if defined _notify_included\n#endinput\n#endif\n#define _notify_included\n" + header, sdk, nil, false},
		{"ordinary unqualified path", stock + strings.ReplaceAll(loc, "api/", "") + bad, "native notify(const text[], any:...);\n", sdk, []string{`"%s"`}, false},
		{"ordinary header, no custom guess", stock + loc + bad, "native notify(const text[], any:...);\n", sdk, []string{`"%s"`}, false},
		{"annotated and ordinary declarations together", stock + loc + bad, header + "native bool:available();\n", sdk, []string{`"%d"`, `"%s"`}, false},
		{"ordinary native body not modeled", stock + loc + bad, "stock notify(const text[], any:...) { return 1; }\n", sdk, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "api/notify.inc"
			if strings.Contains(tc.source, `"notify.inc"`) {
				name = "notify.inc"
			}
			files := []File{{Path: "plugin.sma", Source: []byte(tc.source), StockIncludes: tc.sdk}, {Path: name, Source: []byte(tc.header)}}
			if tc.alias {
				files = append(files, File{Path: "api/NOTIFY.INC", Source: []byte(tc.header)})
			}
			got, err := engine.Analyze(files...)
			if err != nil || len(got) != len(tc.want) {
				t.Fatalf("want spans %v; got %+v err=%v", tc.want, got, err)
			}
			for i, finding := range got {
				if finding.Path != "plugin.sma" || tc.source[finding.Start.Offset:finding.End.Offset] != tc.want[i] {
					t.Fatalf("unexpected finding %+v", finding)
				}
			}
		})
	}
}
