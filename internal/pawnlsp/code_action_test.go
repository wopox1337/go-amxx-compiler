package pawnlsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const actionMethod = "textDocument/codeAction"
const quickFixCapabilities = `{
  "capabilities": {
    "workspace": {"workspaceEdit":{"documentChanges":true}},
    "textDocument": {
      "publishDiagnostics":{"versionSupport":true,"dataSupport":true},
      "codeAction":{"codeActionLiteralSupport":{"codeActionKind":{"valueSet":["quickfix"]}}}
    }
  }
}`
const actionSource = "#pragma semicolon 1\r\n" +
	"enum Badge:BadgeCount { FirstBadge };\r\n" +
	"public plugin_init() {\r\n" +
	"    new Badge:tagged = Badge:1;\r\n" +
	"    return _:/* я🐱 */ Badge:Badge:tagged;\r\n" +
	"}\r\n"

func actionRequest(id string, selection documentRange, diagnostics []diagnostic, only ...string) string {
	body, err := json.Marshal(map[string]any{
		"textDocument": map[string]string{"uri": uri},
		"range":        selection,
		"context":      map[string]any{"diagnostics": diagnostics, "only": only},
	})
	if err != nil {
		panic(err)
	}
	return request(id, actionMethod, string(body))
}

func quickFixDiagnostic(t *testing.T, version int, source string) diagnostic {
	t.Helper()
	pub := publications(t, request("1", "initialize", quickFixCapabilities)+open(version, source)+
		request("2", "shutdown", "")+request("", "exit", ""))
	if len(pub) != 1 || pub[0].Params.Version == nil || *pub[0].Params.Version != int32(version) ||
		len(pub[0].Params.Diagnostics) != 1 {
		t.Fatalf("publication: %+v", pub)
	}
	d := pub[0].Params.Diagnostics[0]
	if d.Code != "tags.repeated-cast" || d.Data == nil || d.Data.Version != int32(version) || d.Data.Revision != 1 {
		t.Fatalf("diagnostic: %+v", d)
	}
	return d
}

func TestQuickFixIsVersionedReadOnlyAndUsesExactRange(t *testing.T) {
	const version = 7
	d := quickFixDiagnostic(t, version, actionSource)
	wantRange := documentRange{position{4, 29}, position{4, 35}}
	if d.Range != wantRange {
		t.Fatalf("diagnostic range = %+v, want %+v", d.Range, wantRange)
	}
	at := documentRange{d.Range.Start, d.Range.Start}
	input := request("1", "initialize", quickFixCapabilities) + open(version, actionSource) +
		actionRequest("2", at, []diagnostic{d}, "quickfix") +
		actionRequest("3", at, []diagnostic{d}, "refactor") +
		actionRequest("4", documentRange{d.Range.End, d.Range.End}, []diagnostic{d}) +
		actionRequest("5", at, nil) +
		actionRequest("6", at, []diagnostic{d}) + // repeated request cannot have changed the buffer
		request("7", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 7 {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
	if !bytes.Contains(replies[0].Result, []byte(`"codeActionProvider":{"codeActionKinds":["quickfix"]}`)) {
		t.Fatalf("quickfix not advertised: %s", replies[0].Result)
	}
	for _, i := range []int{1, 5} {
		var actions []codeAction
		if err := json.Unmarshal(replies[i].Result, &actions); err != nil || len(actions) != 1 {
			t.Fatalf("result %d: %s; %v", i, replies[i].Result, err)
		}
		a := actions[0]
		if a.Kind != "quickfix" || a.Title == "" || len(a.Diagnostics) != 1 || a.Diagnostics[0].Range != wantRange ||
			len(a.Edit.DocumentChanges) != 1 {
			t.Fatalf("action wiring: %+v", a)
		}
		changes := a.Edit.DocumentChanges[0]
		if changes.TextDocument != (versionedDocumentIdentifier{uri, version}) || len(changes.Edits) != 1 ||
			changes.Edits[0].Range != wantRange || changes.Edits[0].NewText != "" {
			t.Fatalf("unexpected edit: %+v", changes)
		}
		start, validStart := byteOffset(actionSource, changes.Edits[0].Range.Start)
		end, validEnd := byteOffset(actionSource, changes.Edits[0].Range.End)
		if !validStart || !validEnd || actionSource[start:end] != "Badge:" {
			t.Fatal("edit must delete only the second cast")
		}
	}
	for _, i := range []int{2, 3, 4} {
		if string(replies[i].Result) != "[]" {
			t.Fatalf("non-matching action reply %d: %s", i, replies[i].Result)
		}
	}
}

func TestQuickFixRefusesStaleReopenedAndUnknownDiagnostics(t *testing.T) {
	d := quickFixDiagnostic(t, 3, actionSource)
	noData, wrongRange, wrongSource := d, d, d
	noData.Data = nil
	wrongRange.Range.End.Character--
	wrongSource.Source = "other"
	at := documentRange{d.Range.Start, d.Range.Start}
	client := request("1", "initialize", quickFixCapabilities) + open(3, actionSource)
	input := client +
		actionRequest("2", at, []diagnostic{noData, wrongRange, wrongSource}) +
		fullChange(4, actionSource) + // no text change, still a new snapshot
		actionRequest("3", at, []diagnostic{d}) +
		request("", "textDocument/didClose", fmt.Sprintf(`{"textDocument":{"uri":%q}}`, uri)) +
		actionRequest("4", at, []diagnostic{d}) +
		open(3, actionSource) + // a reused document version is still not the old snapshot
		actionRequest("5", at, []diagnostic{d}) +
		request("6", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 6 {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
	for i := 1; i <= 4; i++ {
		if string(replies[i].Result) != "[]" {
			t.Fatalf("stale or invalid action reply %d: %s", i, replies[i].Result)
		}
	}
}

func TestQuickFixUsesSafePlannerAndNegotiatesVersionedEdits(t *testing.T) {
	unsafe := strings.Replace(actionSource, "Badge:Badge:tagged", "Badge:/*keep*/Badge:tagged", 1)
	d := quickFixDiagnostic(t, 1, unsafe)
	at := documentRange{d.Range.Start, d.Range.Start}
	replies, err := run(t, request("1", "initialize", quickFixCapabilities)+open(1, unsafe)+
		actionRequest("2", at, []diagnostic{d})+request("3", "shutdown", "")+request("", "exit", ""))
	if err != nil || len(replies) != 3 || string(replies[1].Result) != "[]" {
		t.Fatalf("planner allowed a noncontiguous cast: replies=%+v err=%v", replies, err)
	}

	for _, capability := range []string{"documentChanges", "dataSupport"} {
		capabilities := strings.Replace(quickFixCapabilities, fmt.Sprintf(`"%s":true`, capability),
			fmt.Sprintf(`"%s":false`, capability), 1)
		init := request("1", "initialize", capabilities)
		replies, err := run(t, init+open(1, actionSource)+
			actionRequest("2", at, []diagnostic{d})+request("3", "shutdown", "")+request("", "exit", ""))
		if err != nil || len(replies) != 3 || bytes.Contains(replies[0].Result, []byte("codeActionProvider")) ||
			replies[1].Error == nil || replies[1].Error.Code != -32601 {
			t.Fatalf("missing %s capability: replies=%+v err=%v", capability, replies, err)
		}
		pub := publications(t, init+open(1, actionSource)+request("2", "shutdown", "")+request("", "exit", ""))
		if len(pub) != 1 || len(pub[0].Params.Diagnostics) != 1 || pub[0].Params.Diagnostics[0].Data != nil {
			t.Fatalf("missing %s capability changed diagnostics: %+v", capability, pub)
		}
	}
}
