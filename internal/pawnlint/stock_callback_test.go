package pawnlint

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestMissingLiteralCallbackAnalysis(t *testing.T) {
	headers := map[string][]byte{
		"layer.inc":       []byte("#include <amxmodx>\n#include <fakemeta>\n#include <hamsandwich>\n"),
		"amxmodx.inc":     []byte("native register_clcmd(cmd[], function[]);\nnative set_task(Float:delay, function[]);\npublic SdkHandler() {}\n"),
		"fakemeta.inc":    []byte("native register_forward(type, function[], post = 0);\n"),
		"hamsandwich.inc": []byte("native RegisterHam(type, target[], function[]);\n"),
	}
	for _, tc := range []struct {
		name, source, want string
	}{
		{"command", `register_clcmd("command", "MissingCmd");`, `"MissingCmd"`},
		{"task", `set_task(1.0, "MissingTask");`, `"MissingTask"`},
		{"nested arg does not reorder slots", `register_forward(get_type(1, 2), "MissingFM", 0);`, `"MissingFM"`},
		{"ham", `RegisterHam(Ham_Spawn, "player", "MissingHam");`, `"MissingHam"`},
		{"callback in transitive include", `set_task(1.0, "SdkHandler");`, ""},
		{"existing public", `public Local() {} public run() { set_task(1.0, "Local"); }`, ""},
		{"forward declaration", `forward Later(); public run() { set_task(1.0, "Later"); }`, ""},
		{"private function conservatively ignored", `Local() {} public run() { set_task(1.0, "Local"); }`, ""},
		{"public shorthand", `@Local() {} public run() { set_task(1.0, "Local"); }`, ""},
		{"local native lookalike", `native register_clcmd(x[], y[]); public run() { register_clcmd("cmd", "Missing"); }`, ""},
		{"local shadow", `new set_task; set_task(1.0, "Missing");`, ""},
		{"dynamic name", `new name[32]; set_task(1.0, name);`, ""},
		{"string concatenation", `set_task(1.0, "Missing" + "Task");`, ""},
		{"escape", `set_task(1.0, "Missing^n");`, ""},
		{"empty callback", `set_task(1.0, "");`, ""},
		{"named arg", `RegisterHam(.function = "MissingFunc", .target = "player", .type = Ham_Spawn);`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.source
			if !strings.HasPrefix(body, "public ") && !strings.Contains(body, "public run") {
				body = "public run() { " + body + " }"
			}
			source := "#include <layer>\n" + body + "\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = MissingLiteralCallback, Warning
			checkMissingLiteralCallback(&c)
			assertCallback(t, source, c.findings, tc.want)
		})
	}
}

func assertCallback(t *testing.T, source string, got []Finding, want string) {
	t.Helper()
	if want == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected findings %+v", got)
		}
		return
	}
	if len(got) != 1 || got[0].Rule != MissingLiteralCallback ||
		source[got[0].Start.Offset:got[0].End.Offset] != want ||
		!strings.Contains(got[0].Message, want) {
		t.Fatalf("want finding for %s; got %+v", want, got)
	}
}

func TestStockAMXX1105490MissingLiteralCallback(t *testing.T) {
	path := os.Getenv("AMXX_METADATA_SDK_GZIP")
	if path == "" {
		t.Skip("set AMXX_METADATA_SDK_GZIP to the pinned stock Playground includes.json.gz")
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
	stock := &StockIncludes{SDK: StockAMXX1105490, NoImplicitPrefix: true, NoExternalSymbols: true, ReadResolved: func(name string) ([]byte, bool) {
		data, ok := headers[name]
		return []byte(data), ok
	}}
	override := *stock
	override.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := stock.ReadResolved(name)
		if name == "core.inc" || name == "fakemeta_const.inc" || name == "ham_const.inc" {
			data = append(data, ' ')
		}
		return data, ok
	}
	engine := configured(t, `{"rules":{"amxx.missing-literal-callback":"warning"}}`)
	arityEngine := configured(t, `{"rules":{"amxx.literal-callback-arity":"warning"}}`)
	call := "#include <amxmodx>\npublic Command(id, level, cid, extra) {}\npublic run() { register_clcmd(\"x\", \"Command\"); }\n"
	for _, proof := range []*StockIncludes{stock, &override, nil} {
		got, err := arityEngine.Analyze(File{Path: "test.sma", Source: []byte(call), StockIncludes: proof})
		if err != nil {
			t.Fatal(err)
		}
		assertCallbackArity(t, call, got, proof == stock)
		task := "#include <amxmodx>\npublic TaskTick(data[], id) {}\npublic run() { set_task(1.0, \"TaskTick\"); }\n"
		got, err = arityEngine.Analyze(File{Path: "test.sma", Source: []byte(task), StockIncludes: proof})
		if err != nil {
			t.Fatal(err)
		}
		expected := ""
		if proof == stock {
			expected = "1"
		}
		assertTaskCallbackArity(t, task, got, expected)
		for _, tc := range []struct{ header, call, expected string }{
			{"fakemeta", `register_forward(FM_StartFrame, "FrameHook")`, "register_forward supplies only 0"},
			{"fakemeta", `register_forward(FM_GetGameDescription, "FrameHook")`, "register_forward supplies only 0"},
			{"fakemeta", `register_forward(FM_CreateInstBaseline, "FrameHook")`, ""},
			{"hamsandwich", `RegisterHam(Ham_Spawn, "player", "FrameHook")`, "RegisterHam supplies only 1"},
			{"hamsandwich", `RegisterHam(Ham_Player_Jump, "player", "FrameHook")`, "RegisterHam supplies only 1"},
			{"hamsandwich", `RegisterHam(Ham_CS_Item_CanDrop, "player", "FrameHook")`, ""},
		} {
			source := "#include <" + tc.header + ">\npublic FrameHook(id, extra) {}\npublic run() { " + tc.call + "; }\n"
			got, err := arityEngine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: proof})
			if err != nil {
				t.Fatal(err)
			}
			expected := ""
			if proof == stock {
				expected = tc.expected
			}
			assertSelectorCallbackArity(t, source, got, expected)
		}
	}

	all := "#include <amxmodx>\n#include <fakemeta>\n#include <hamsandwich>\n"
	for _, tc := range []struct {
		name, preamble, call, want string
		sdk                        *StockIncludes
	}{
		{"clcmd", "#include <amxmodx>\n", `register_clcmd("command", "MissingCommand");`, `"MissingCommand"`, stock},
		{"task", "#include <amxmodx>\n", `set_task(1.0, "MissingTask");`, `"MissingTask"`, stock},
		{"fakemeta", "#include <fakemeta>\n", `register_forward(FM_Think, "MissingThink");`, `"MissingThink"`, stock},
		{"ham", "#include <hamsandwich>\n", `RegisterHam(Ham_Spawn, "player", "MissingSpawn");`, `"MissingSpawn"`, stock},
		{"all stock headers", all, `RegisterHam(Ham_Spawn, "player", "MissingSpawn");`, `"MissingSpawn"`, stock},
		{"no SDK proof", all, `set_task(1.0, "MissingTask");`, "", nil},
		{"modified transitive core", all, `set_task(1.0, "MissingTask");`, "", &override},
		{"unverified mixed workspace", all + "#include <reapi>\n", `set_task(1.0, "MissingTask");`, "", stock},
		{"root macro", all + "#define CB \"MissingTask\"\n", `set_task(1.0, CB);`, "", stock},
		{"named call", all, `set_task(.function = "MissingTask", .time = 1.0);`, "", stock},
		{"existing public", all + "public Present() {}\n", `set_task(1.0, "Present");`, "", stock},
		{"suppression", all, "// pawnlint-disable-next-line amxx.missing-literal-callback -- intentional\n" + `set_task(1.0, "MissingTask");`, "", stock},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.preamble + "public plugin_init() {\n" + tc.call + "\n}\n"
			got, err := engine.Analyze(File{Path: "test.sma", Source: []byte(source), StockIncludes: tc.sdk})
			if err != nil {
				t.Fatal(err)
			}
			assertCallback(t, source, got, tc.want)
		})
	}
}
