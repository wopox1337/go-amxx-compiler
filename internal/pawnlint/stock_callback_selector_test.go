package pawnlint

import (
	"strings"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

func TestVerifiedSelectorCallbackArity(t *testing.T) {
	headers := map[string][]byte{
		"fakemeta.inc":       []byte("#include <fakemeta_const>\nnative register_forward(type, const fn[], post = 0);\n"),
		"fakemeta_const.inc": []byte("enum { FM_Spawn, FM_Think, FM_Use, FM_Touch, FM_ClientDisconnect, FM_StartFrame, FM_AddToFullPack, FM_GetGameDescription, FM_KeyValue, FM_CreateInstBaseline, FM_Other };\n"),
		"hamsandwich.inc":    []byte("#include <ham_const>\nnative HamHook:RegisterHam(Ham:kind, const target[], const fn[], post = 0, bool:specialbot = false);\n"),
		"ham_const.inc":      []byte("enum Ham { Ham_Spawn, Ham_Think, Ham_Touch, Ham_Killed, Ham_TakeDamage, Ham_SC_IsPhysX, Ham_CS_Item_CanDrop };\n"),
	}
	for _, tc := range []struct {
		name, formals, call, want string
	}{
		{"FM entity", "id, extra", `register_forward(FM_Think, "FrameHook")`, "register_forward supplies only 1"},
		{"FM post", "id, extra", `register_forward(FM_Spawn, "FrameHook", 1)`, "register_forward supplies only 1"},
		{"FM no args", "id", `register_forward(FM_StartFrame, "FrameHook")`, "register_forward supplies only 0"},
		{"FM two args", "id, other, extra", `register_forward(FM_Touch, "FrameHook")`, "register_forward supplies only 2"},
		{"FM pack seven args", "entityState, ent, e, host, flags, player, set, extra", `register_forward(FM_AddToFullPack, "FrameHook")`, "register_forward supplies only 7"},
		{"FM description zero", "id", `register_forward(FM_GetGameDescription, "FrameHook")`, "register_forward supplies only 0"},
		{"FM complex registration abstains", "id, extra", `register_forward(FM_KeyValue, "FrameHook")`, ""},
		{"FM differently named selector abstains", "id, extra", `register_forward(FM_CreateInstBaseline, "FrameHook")`, ""},
		{"FM ignore trailing", "id", `register_forward(FM_Use, "FrameHook")`, ""},
		{"Ham entity", "id, extra", `RegisterHam(Ham_Spawn, "player", "FrameHook")`, "RegisterHam supplies only 1"},
		{"Ham exact", "id, attacker, gib", `RegisterHam(Ham_Killed, "player", "FrameHook")`, ""},
		{"Ham excess", "id, attacker, gib, extra", `RegisterHam(Ham_Killed, "player", "FrameHook")`, "RegisterHam supplies only 3"},
		{"Ham generates five arguments", "victim, inflictor, attacker, Float:damage, damageBits, extra", `RegisterHam(Ham_TakeDamage, "player", "FrameHook")`, "RegisterHam supplies only 5"},
		{"Ham valid shorter damage handler", "victim, inflictor, attacker", `RegisterHam(Ham_TakeDamage, "player", "FrameHook")`, ""},
		{"Ham removed hook", "id, extra", `RegisterHam(Ham_SC_IsPhysX, "player", "FrameHook")`, ""},
		{"Ham key not literal name match", "id, extra", `RegisterHam(Ham_CS_Item_CanDrop, "player", "FrameHook")`, ""},
		{"Ham post", "id, other, extra", `RegisterHam(Ham_Touch, "player", "FrameHook", 1)`, "RegisterHam supplies only 2"},
		{"not in verified subset", "id, extra", `register_forward(FM_Other, "FrameHook")`, ""},
		{"foreign selector", "id, extra", `register_forward(Ham_Spawn, "FrameHook")`, ""},
		{"raw numeric selector", "id, extra", `register_forward(1, "FrameHook")`, ""},
		{"computed selector", "id, extra", `register_forward(FM_Think + 1, "FrameHook")`, ""},
		{"local selector shadow", "id, extra", `new FM_Think; register_forward(FM_Think, "FrameHook")`, ""},
		{"no enum in call", "id, extra", `new kind; register_forward(kind, "FrameHook")`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "#include <fakemeta>\n#include <hamsandwich>\npublic FrameHook(" + tc.formals +
				") {}\npublic run() { " + tc.call + "; }\n"
			tree := syntax.Parse("test.sma", []byte(source), syntax.ParseOptions{})
			if len(tree.Diagnostics) != 0 {
				t.Fatalf("invalid fixture: %+v", tree.Diagnostics)
			}
			c := newContextWithResolvedModes(&tree, true)
			c.language = &languageFacts{stockSymbols: analyzeStockBindings(&tree, syntax.ParseOptions{}, headers)}
			c.rule, c.severity = LiteralCallbackArity, Warning
			checkLiteralCallbackArity(&c)
			assertSelectorCallbackArity(t, source, c.findings, tc.want)
		})
	}
}

func assertSelectorCallbackArity(t *testing.T, source string, got []Finding, expected string) {
	t.Helper()
	if expected == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected findings: %+v", got)
		}
		return
	}
	formal := "extra"
	switch {
	case strings.HasSuffix(expected, "only 0"):
		formal = "id"
	case strings.HasSuffix(expected, "only 1") && strings.Contains(source, "FrameHook(id, other"):
		formal = "other"
	}
	if len(got) != 1 || got[0].Rule != LiteralCallbackArity ||
		source[got[0].Start.Offset:got[0].End.Offset] != formal ||
		!strings.HasSuffix(got[0].Message, expected) {
		t.Fatalf("expected callback warning ending in %q; got %+v", expected, got)
	}
}
