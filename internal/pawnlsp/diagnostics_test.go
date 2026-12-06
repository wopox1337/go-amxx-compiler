package pawnlsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const diagnosticSource = "public demo(flag) {\r\n\tif (flag) { return 1; } else { exit 3; }\r\n\t/* я🐱 */ print(7);\r\n}\r\n"

func publications(t *testing.T, input string) []diagnosticsNotification {
	t.Helper()
	var output bytes.Buffer
	if err := Serve(strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(&output)
	var result []diagnosticsNotification
	for r.Buffered()+output.Len() > 0 {
		raw, err := readMessage(r)
		if err != nil {
			t.Fatal(err)
		}
		var n diagnosticsNotification
		if err := json.Unmarshal(raw, &n); err != nil {
			t.Fatal(err)
		}
		if n.Method == "" {
			continue
		}
		if n.JSONRPC != "2.0" || n.Method != "textDocument/publishDiagnostics" ||
			n.Params.Diagnostics == nil || n.Params.URI != uri || bytes.Contains(raw, []byte(`"id":`)) {
			t.Fatalf("invalid publication: %s", raw)
		}
		result = append(result, n)
	}
	return result
}

func fullChange(version int, text string) string {
	body, err := json.Marshal([]map[string]string{{"text": text}})
	if err != nil {
		panic(err)
	}
	return change(version, string(body))
}

func TestLintPublicationVersionsAndClearing(t *testing.T) {
	closeDoc := request("", "textDocument/didClose", fmt.Sprintf(`{"textDocument":{"uri":%q}}`, uri))
	input := request("1", "initialize",
		`{"capabilities":{"textDocument":{"publishDiagnostics":{"versionSupport":true}}}}`) +
		open(1, diagnosticSource) +
		fullChange(1, "") + // stale: no publication
		open(9, "") + // duplicate open: no publication
		request("", "$/cancelRequest", `{"id":99}`) + // diagnostics are push notifications
		fullChange(2, "public demo() {\nreturn 1;\n}\n") +
		fullChange(3, diagnosticSource) +
		change(4, `[{"range":[],"text":"not a full snapshot"}]`) +
		fullChange(5, diagnosticSource) +
		fullChange(6, strings.Repeat("x", maxDiagnosticSourceBytes+1)) +
		fullChange(7, diagnosticSource) +
		closeDoc + closeDoc + fullChange(8, diagnosticSource) +
		open(1, diagnosticSource) + // reuse of the URI with a reset version
		request("2", "shutdown", "") + fullChange(2, "") + request("", "exit", "")
	out := publications(t, input)
	wantVersions := []int32{1, 2, 3, 4, 5, 6, 7, -1, 1}
	if len(out) != len(wantVersions) {
		t.Fatalf("got %d publications, want %d: %+v", len(out), len(wantVersions), out)
	}
	for i, want := range wantVersions {
		p := out[i].Params
		if want < 0 && p.Version != nil || want >= 0 && (p.Version == nil || *p.Version != want) {
			t.Fatalf("publication %d version=%v, want %d", i, p.Version, want)
		}
		if i == 1 || i == 3 || i == 5 || i == 7 {
			if len(p.Diagnostics) != 0 {
				t.Fatalf("publication %d should clear: %+v", i, p.Diagnostics)
			}
			continue
		}
		if len(p.Diagnostics) != 1 {
			t.Fatalf("publication %d: %+v", i, p.Diagnostics)
		}
		d := p.Diagnostics[0]
		if d.Source != "pawnlint" || d.Code != "flow.unreachable-after-branch" || d.Severity != 2 ||
			d.Range.Start != (position{2, 11}) || d.Range.End != (position{2, 16}) {
			t.Fatalf("publication %d: %+v", i, d)
		}
	}
}

func TestLintPublicationDoesNotGuessOpenSource(t *testing.T) {
	input := request("1", "initialize", "{}") +
		open(1, "#include <missing>\n"+diagnosticSource) +
		fullChange(2, "#define print(%1) return %1\n"+diagnosticSource) +
		fullChange(3, diagnosticSource) +
		request("2", "shutdown", "") + request("", "exit", "")
	out := publications(t, input)
	if len(out) != 3 || len(out[0].Params.Diagnostics) != 0 ||
		len(out[1].Params.Diagnostics) != 0 || len(out[2].Params.Diagnostics) != 1 ||
		out[2].Params.Version != nil {
		t.Fatalf("unexpected publications: %+v", out)
	}
}

func TestLintPublicationCap(t *testing.T) {
	var source strings.Builder
	for i := 0; i < maxPublishedDiagnostics+20; i++ {
		fmt.Fprintf(&source, "public demo%d(flag) {\nif (flag) { return 1; } else { exit 3; }\nprint(7);\n}\n", i)
	}
	out := publications(t, request("1", "initialize", "{}")+open(1, source.String())+
		request("2", "shutdown", "")+request("", "exit", ""))
	if len(out) != 1 || len(out[0].Params.Diagnostics) != maxPublishedDiagnostics {
		t.Fatalf("publication size: %+v", out)
	}
	if got := out[0].Params.Diagnostics[maxPublishedDiagnostics-1].Range.Start.Line; got != 4*(maxPublishedDiagnostics-1)+2 {
		t.Fatalf("last diagnostic line = %d", got)
	}
}

func TestLintPublicationSharedRulesAndSuppression(t *testing.T) {
	source, err := os.ReadFile("../pawnlint/testdata/language/positive.sma")
	if err != nil {
		t.Fatal(err)
	}
	suppressed := strings.Replace(string(source), "    return 4;", "    // pawnlint-disable-next-line flow.unreachable-after-branch -- intentional fixture\n    return 4;", 1)
	out := publications(t, request("1", "initialize", "{}")+open(1, string(source))+
		fullChange(2, suppressed)+request("2", "shutdown", "")+request("", "exit", ""))
	want := [][]string{
		{"scope.unused-private-stock", "scope.parameter-shadows-function", "flow.unreachable-after-branch", "tags.repeated-cast"},
		{"scope.unused-private-stock", "scope.parameter-shadows-function", "tags.repeated-cast"},
	}
	if len(out) != len(want) {
		t.Fatalf("publications: %+v", out)
	}
	for i, n := range out {
		got := []string{}
		for _, d := range n.Params.Diagnostics {
			got = append(got, string(d.Code))
		}
		if !slices.Equal(got, want[i]) {
			t.Fatalf("publication %d rules = %v, want %v", i, got, want[i])
		}
	}
}

func TestLintMessageBoundKeepsUTF8(t *testing.T) {
	message := strings.Repeat("🐱", maxDiagnosticMessageBytes)
	got := truncateDiagnosticMessage(message)
	if len(got) > maxDiagnosticMessageBytes || !utf8.ValidString(got) || !strings.HasSuffix(got, "…") {
		t.Fatalf("invalid truncated message of %d bytes: %q", len(got), got)
	}
}
