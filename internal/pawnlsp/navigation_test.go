package pawnlsp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func navigationRequest(id, method string, line, col int) string {
	return request(id, method, fmt.Sprintf(`{"textDocument":{"uri":%q},"position":{"line":%d,"character":%d}}`, uri, line, col))
}

const hoverMethod = "textDocument/hover"
const definitionMethod = "textDocument/definition"

func TestNavigationReferencesDeclarationsAndUTF16(t *testing.T) {
	// This mirrors an AMXX callback with a stock helper; no SDK resolution
	// is needed to verify the lexical targets.
	source := "stock pointsForRound(active, streak) {\r\n" +
		"    new award = active + streak;\r\n" +
		"    return /* я🐱 */ award;\r\n" +
		"}\r\n" +
		"public plugin_init() {\r\n" +
		"    new award = pointsForRound(1, 2);\r\n" +
		"    return award;\r\n" +
		"}\r\n"
	input := request("1", "initialize", "{}") + open(1, source) +
		navigationRequest("2", definitionMethod, 2, 21) +
		navigationRequest("3", hoverMethod, 2, 22) +
		navigationRequest("4", definitionMethod, 1, 16) +
		navigationRequest("5", definitionMethod, 5, 23) +
		navigationRequest("6", definitionMethod, 6, 11) +
		navigationRequest("7", hoverMethod, 1, 8) +
		navigationRequest("8", hoverMethod, 2, 16) + // middle of emoji's surrogate pair
		navigationRequest("9", definitionMethod, 1, 99) +
		navigationRequest("10", definitionMethod, 9, 0) +
		navigationRequest("11", definitionMethod, 2, 26) + // semicolon
		request("12", definitionMethod, fmt.Sprintf(`{"textDocument":{"uri":%q},"position":{"line":2}}`, uri)) +
		request("13", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 13 {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
	for i, want := range map[int]documentRange{
		1: {position{1, 8}, position{1, 13}},
		3: {position{0, 21}, position{0, 27}},
		4: {position{0, 6}, position{0, 20}},
		5: {position{5, 8}, position{5, 13}},
	} {
		var d definition
		if err := json.Unmarshal(replies[i].Result, &d); err != nil || d.URI != uri || d.Range != want {
			t.Fatalf("definition reply %d: %+v, want range %+v, err=%v", i, replies[i], want, err)
		}
	}
	for i, want := range map[int]documentRange{2: {position{2, 21}, position{2, 26}}, 6: {position{1, 8}, position{1, 13}}} {
		var h hover
		if err := json.Unmarshal(replies[i].Result, &h); err != nil || h.Range != want ||
			h.Contents.Kind != "plaintext" || h.Contents.Value != "Pawn variable: award" {
			t.Fatalf("hover reply %d: %+v, want range %+v, err=%v", i, replies[i], want, err)
		}
	}
	for _, i := range []int{7, 9, 11} {
		if replies[i].Error == nil || replies[i].Error.Code != -32602 {
			t.Fatalf("invalid position reply %d: %+v", i, replies[i])
		}
	}
	for _, i := range []int{8, 10} {
		if string(replies[i].Result) != "null" {
			t.Fatalf("line ending and punctuation are not symbols: %+v", replies[i])
		}
	}
}

func TestNavigationConservativeAndSnapshotOnly(t *testing.T) {
	const use = "public plugin_init() { return points(); }"
	const decl = "stock points() { return 1; }"
	const col = 30 // start of points() in use
	positive := "#pragma semicolon 1\n" + decl + "\n" + use
	cases := []struct {
		name, source string
		line         int
		known        bool
	}{
		{"closed", positive, 2, true},
		{"missing-name", "stock other() { return 1; }\n" + use, 1, false},
		{"indistinguishable-duplicates", decl + "\n" + decl + "\n" + use, 2, false},
		{"include", "#include <fake>\n" + decl + "\n" + use, 2, false},
		{"macro", "#define points another\n" + decl + "\n" + use, 2, false},
		{"conditional-declaration", "#if UNKNOWN\n" + decl + "\n#endif\n" + use, 3, false},
		{"conditional-reference", decl + "\n#if UNKNOWN\n" + use + "\n#endif\n", 2, false},
		{"unrelated-conditional", decl + "\n#if UNKNOWN\nstock alternative() { return 2; }\n#endif\n" + use, 4, true},
		{"recovered", "new x = ;\n" + decl + "\n" + use, 2, false},
		{"oversized", decl + "\n" + use + "\n//" + strings.Repeat("x", maxNavigationBytes), 1, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := request("1", "initialize", "{}") + navigationRequest("2", definitionMethod, tc.line, col) +
				open(1, tc.source) + navigationRequest("3", definitionMethod, tc.line, col) +
				navigationRequest("4", hoverMethod, tc.line, col) +
				change(2, `[{"range":[],"text":"not a full change"}]`) +
				navigationRequest("5", definitionMethod, tc.line, col) +
				fullChange(1, tc.source) + navigationRequest("6", definitionMethod, tc.line, col) +
				request("7", "shutdown", "") + request("", "exit", "")
			replies, err := run(t, input)
			if err != nil || len(replies) != 7 {
				t.Fatalf("replies=%+v err=%v", replies, err)
			}
			for _, i := range []int{1, 2, 3, 4, 5} {
				want := tc.known && (i == 2 || i == 3)
				if replies[i].Error != nil || (string(replies[i].Result) != "null") != want {
					t.Fatalf("reply %d: result=%s error=%+v; expected symbol %t", i, replies[i].Result, replies[i].Error, want)
				}
			}
		})
	}
}

func TestUTF16ByteOffsetRoundTrip(t *testing.T) {
	const text = "a🐱я\r\n中\rb\n"
	c := positionCursor{source: text}
	for _, want := range []int{0, 1, 5, 7, 9, 12, 13, 14, 15} {
		if !c.advance(want) {
			t.Fatalf("invalid fixture offset %d", want)
		}
		if got, ok := byteOffset(text, c.pos); !ok || got != want {
			t.Fatalf("round trip: %+v -> %d, %t; want %d", c.pos, got, ok, want)
		}
	}
	for i, want := range []int{7, 12, 14, 15} {
		if got, ok := byteOffset(text, position{i, 99}); !ok || got != want {
			t.Fatalf("clamp line %d -> %d, %t; want %d", i, got, ok, want)
		}
	}
}
