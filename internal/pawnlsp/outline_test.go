package pawnlsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const outlineMethod = "textDocument/documentSymbol"
const hierarchicalOutline = `{"capabilities":{"textDocument":{"documentSymbol":{
	"hierarchicalDocumentSymbolSupport":true,
	"symbolKind":{"valueSet":[10,12,13,14,22]}
}}}}`

const outlineSource = "#pragma semicolon 1\r\n" +
	"new rounds = 0, /* я🐱 */ streak = 2;\r\n" +
	"const MaxScore = 30;\r\n" +
	"enum Badge:BadgeCount {\r\n" +
	"    Bronze = 1,\r\n" +
	"    Silver\r\n" +
	"};\r\n" +
	"native get_user_userid(index);\r\n" +
	"forward round_started();\r\n" +
	"public plugin_init() {\r\n" +
	"    new score = points(rounds);\r\n" +
	"    return score;\r\n" +
	"}\r\n" +
	"stock points(value) { return value + streak; }\r\n"

func outlineRequest(id string) string {
	return request(id, outlineMethod, fmt.Sprintf(`{"textDocument":{"uri":%q}}`, uri))
}

func outlineReplies(t *testing.T, init, events string) []testResponse {
	t.Helper()
	replies, err := run(t, request("1", "initialize", init)+events+
		request("9", "shutdown", "")+request("", "exit", ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(replies) == 0 || !bytes.Contains(replies[0].Result, []byte(`"documentSymbolProvider":true`)) {
		t.Fatalf("outline not advertised: %+v", replies)
	}
	return replies
}

func TestHierarchicalOutlineUsesDeclarationSpansAndUTF16(t *testing.T) {
	out := outlineReplies(t, hierarchicalOutline, open(2, outlineSource)+outlineRequest("2"))
	if len(out) != 3 {
		t.Fatalf("responses: %+v", out)
	}
	var syms []documentSymbol
	if err := json.Unmarshal(out[1].Result, &syms); err != nil {
		t.Fatal(err)
	}
	want := []string{"rounds", "streak", "MaxScore", "Badge", "BadgeCount", "get_user_userid", "round_started", "plugin_init", "points"}
	got := make([]string, len(syms))
	for i, sym := range syms {
		got[i] = sym.Name
		if comparePosition(sym.Range.Start, sym.SelectionRange.Start) > 0 ||
			comparePosition(sym.Range.End, sym.SelectionRange.End) < 0 {
			t.Fatalf("selection range outside declaration: %+v", sym)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("names = %v; want %v", got, want)
	}
	if syms[1].Kind != symbolVariable || syms[1].SelectionRange != (documentRange{position{1, 26}, position{1, 32}}) ||
		syms[2].Kind != symbolConstant || syms[4].Detail != "enum size" ||
		syms[5].Detail != "native" || syms[6].Detail != "forward" ||
		syms[7].Kind != symbolFunction || syms[7].Range != (documentRange{position{9, 0}, position{12, 1}}) ||
		syms[7].SelectionRange != (documentRange{position{9, 7}, position{9, 18}}) {
		t.Fatalf("unexpected symbol types or spans: %+v", syms)
	}
	group := syms[3]
	if group.Kind != symbolEnum || len(group.Children) != 2 || group.Children[0].Kind != symbolEnumMember ||
		group.Children[0].Name != "Bronze" || group.Children[1].Name != "Silver" ||
		group.Children[0].Range != (documentRange{position{4, 4}, position{4, 14}}) {
		t.Fatalf("unexpected enum outline: %+v", group)
	}
}

func TestFlatOutlineNegotiationAndAnonymousEnum(t *testing.T) {
	const source = "enum { Anonymous, Other };\nenum Team { Red, Blue };\npublic run() { return Red; }"
	out := outlineReplies(t, "{}", open(1, source)+outlineRequest("2"))
	var syms []symbolInformation
	if err := json.Unmarshal(out[1].Result, &syms); err != nil {
		t.Fatal(err)
	}
	want := []string{"Anonymous", "Other", "Team", "Red", "Blue", "run"}
	var got []string
	for _, s := range syms {
		got = append(got, s.Name)
		if s.Location.URI != uri {
			t.Fatalf("unexpected URI %+v", s)
		}
	}
	if !slices.Equal(got, want) || syms[0].ContainerName != "" || syms[3].ContainerName != "Team" ||
		syms[3].Kind != symbolConstant || syms[2].Kind != symbolEnum {
		t.Fatalf("flat outline = %+v", syms)
	}
}

func TestOutlineOpenSnapshotAndUncertainty(t *testing.T) {
	base := "new rounds;\n#if UNKNOWN\nnew guarded;\n#endif\npublic run() { return 1; }"
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"ignore-guarded-only", base, 2},
		{"include", "#include <fake>\n" + base, 0},
		{"macro", "#define guard tagged\n" + base, 0},
		{"recovered", "new bad = ;\n" + base, 0},
		{"oversized", base + "\n//" + strings.Repeat("x", maxNavigationBytes), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := outlineReplies(t, hierarchicalOutline,
				outlineRequest("2")+open(1, tc.source)+outlineRequest("3")+
					fullChange(2, "public changed() { return 2; }")+outlineRequest("4")+
					fullChange(1, tc.source)+outlineRequest("5")+
					request("", "textDocument/didClose", fmt.Sprintf(`{"textDocument":{"uri":%q}}`, uri))+outlineRequest("6"))
			want := []int{0, tc.want, 1, 1, 0}
			for i, n := range want {
				var syms []documentSymbol
				if err := json.Unmarshal(out[i+1].Result, &syms); err != nil || len(syms) != n {
					t.Fatalf("reply %d: syms=%+v want count=%d err=%v", i+2, syms, n, err)
				}
				if (i == 2 || i == 3) && syms[0].Name != "changed" {
					t.Fatalf("stale snapshot used: %+v", syms)
				}
			}
		})
	}
}

func TestOutlineCapsAllSymbols(t *testing.T) {
	var source strings.Builder
	source.WriteString("enum Batch {\n")
	for i := 0; i < maxDocumentSymbols+10; i++ {
		fmt.Fprintf(&source, "Item%d,\n", i)
	}
	source.WriteString("};")
	out := outlineReplies(t, hierarchicalOutline, open(1, source.String())+outlineRequest("2"))
	var syms []documentSymbol
	if err := json.Unmarshal(out[1].Result, &syms); err != nil || len(syms) != 1 ||
		len(syms[0].Children) != maxDocumentSymbols-1 {
		t.Fatalf("capped outline = %s; err=%v", out[1].Result, err)
	}
}
