package pawnlsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const uri = "file:///workspace/plugin.sma"

func frame(body string) string { return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body) }

func request(id, method, params string) string {
	extra := ""
	if id != "" {
		extra += `,"id":` + id
	}
	if params != "" {
		extra += `,"params":` + params
	}
	return frame(fmt.Sprintf(`{"jsonrpc":"2.0","method":%q%s}`, method, extra))
}

func open(version int, text string) string {
	params, err := json.Marshal(map[string]any{"textDocument": map[string]any{
		"uri": uri, "languageId": "pawn", "version": version, "text": text,
	}})
	if err != nil {
		panic(err)
	}
	return request("", "textDocument/didOpen", string(params))
}

func change(version int, contentChanges string) string {
	return request("", "textDocument/didChange", fmt.Sprintf(`{"textDocument":{"uri":%q,"version":%d},"contentChanges":%s}`, uri, version, contentChanges))
}

func formatRequest(id string, width int, spaces bool) string {
	return request(id, "textDocument/formatting", fmt.Sprintf(`{"textDocument":{"uri":%q},"options":{"tabSize":%d,"insertSpaces":%t}}`, uri, width, spaces))
}

type testResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func run(t *testing.T, input string) ([]testResponse, error) {
	t.Helper()
	var output bytes.Buffer
	err := Serve(strings.NewReader(input), &output)
	r := bufio.NewReader(&output)
	var replies []testResponse
	for r.Buffered()+output.Len() > 0 {
		raw, err := readMessage(r)
		if err != nil {
			t.Fatal(err)
		}
		var reply testResponse
		if err := json.Unmarshal(raw, &reply); err != nil || reply.JSONRPC != "2.0" {
			t.Fatalf("invalid response: %s (%v)", raw, err)
		}
		if reply.ID == nil {
			continue
		}
		replies = append(replies, reply)
	}
	return replies, err
}

func TestLifecycleAndNegotiation(t *testing.T) {
	input := formatRequest("1", 4, true) + request(`"init"`, "initialize", "{}") +
		request("", "initialized", "{}") + request("2", "initialize", "{}") +
		request("3", "textDocument/codeAction", "{}") + request("4", "shutdown", "") +
		formatRequest("5", 4, true) + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 6 {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
	if got := replies[0].Error.Code; got != -32002 {
		t.Fatalf("pre-init code = %d", got)
	}
	var init struct {
		Capabilities struct {
			PositionEncoding           string `json:"positionEncoding"`
			DocumentFormattingProvider bool   `json:"documentFormattingProvider"`
			DefinitionProvider         bool   `json:"definitionProvider"`
			HoverProvider              bool   `json:"hoverProvider"`
			TextDocumentSync           struct {
				OpenClose bool `json:"openClose"`
				Change    int  `json:"change"`
			} `json:"textDocumentSync"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(replies[1].Result, &init); err != nil {
		t.Fatal(err)
	}
	c := init.Capabilities
	if string(replies[1].ID) != `"init"` || c.PositionEncoding != "utf-16" || !c.TextDocumentSync.OpenClose ||
		c.TextDocumentSync.Change != 1 || !c.DocumentFormattingProvider || !c.DefinitionProvider || !c.HoverProvider {
		t.Fatalf("unexpected capabilities %+v", c)
	}
	if replies[2].Error.Code != -32600 || replies[3].Error.Code != -32601 ||
		string(replies[4].Result) != "null" || replies[5].Error.Code != -32600 {
		t.Fatalf("unexpected lifecycle responses: %+v", replies)
	}
	if _, err := run(t, request("", "exit", "")); !errors.Is(err, ErrExitBeforeShutdown) {
		t.Fatalf("premature exit error = %v", err)
	}
}

func TestFormattingTracksFullSnapshotsWithoutReadingDisk(t *testing.T) {
	input := request("1", "initialize", "{}") + formatRequest("2", 4, true) +
		open(1, "// Привет 🐱\r\npublic demo() {\r\n return 1;\r\n}\r\n") +
		formatRequest("3", 2, true) +
		change(1, `[{"text":"stale update"}]`) +
		formatRequest("4", 2, true) +
		change(2, `[{"text":"public changed() {\n    return 2;\n}\n"}]`) +
		formatRequest("5", 8, false) +
		change(3, `[{"range":[],"text":"not a full snapshot"}]`) +
		formatRequest("6", 2, true) +
		change(4, `[{"text":"public fresh() {\nreturn 3;\n}\n"}]`) +
		formatRequest("7", 4, true) +
		request("", "textDocument/didClose", fmt.Sprintf(`{"textDocument":{"uri":%q}}`, uri)) +
		formatRequest("8", 2, true) + formatRequest("9", 0, true) +
		request("10", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 10 {
		t.Fatalf("replies=%d err=%v", len(replies), err)
	}
	for _, i := range []int{1, 5, 7} {
		if string(replies[i].Result) != "[]" {
			t.Fatalf("expected no edit in response %d: %+v", i, replies[i])
		}
	}
	for _, tc := range []struct {
		index, line, end int
		text             string
	}{
		{2, 2, 1, "  "}, {3, 2, 1, "  "}, {4, 1, 4, "\t"}, {6, 1, 0, "    "},
	} {
		var edits []textEdit
		if err := json.Unmarshal(replies[tc.index].Result, &edits); err != nil {
			t.Fatalf("format %d: %s: %v", tc.index, replies[tc.index].Result, err)
		}
		if len(edits) != 1 || edits[0].Range.Start != (position{tc.line, 0}) ||
			edits[0].Range.End != (position{tc.line, tc.end}) || edits[0].NewText != tc.text {
			t.Fatalf("format %d: %+v", tc.index, edits)
		}
	}
	if replies[8].Error.Code != -32602 {
		t.Fatalf("invalid settings result: %+v", replies[8])
	}
}

func TestPositionCursor(t *testing.T) {
	c := positionCursor{source: "a🐱я\r\n中\rb"}
	for _, tc := range []struct {
		offset int
		pos    position
	}{
		{0, position{0, 0}}, {1, position{0, 1}}, {5, position{0, 3}}, {7, position{0, 4}},
		{9, position{1, 0}}, {12, position{1, 1}}, {13, position{2, 0}}, {14, position{2, 1}},
	} {
		if !c.advance(tc.offset) || c.pos != tc.pos {
			t.Fatalf("advance(%d) = %+v, want %+v", tc.offset, c.pos, tc.pos)
		}
	}
	for _, offset := range []int{2, 8, 15} {
		c := positionCursor{source: c.source}
		if c.advance(offset) {
			t.Fatalf("invalid offset %d accepted", offset)
		}
	}
}

func TestInvalidMessagesAndTransportLimits(t *testing.T) {
	input := frame("{") + frame(`[{"jsonrpc":"2.0","method":"initialize"}]`) +
		request("true", "initialize", "{}") + request("1", "initialize", "{}") +
		request("2", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 5 || replies[0].Error.Code != -32700 ||
		replies[1].Error.Code != -32600 || replies[2].Error.Code != -32600 {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
	for _, msg := range []string{
		"Content-Length: 1\r\nContent-Length: 1\r\n\r\n0",
		"Content-Length: 2097153\r\n\r\n", "Content-Length: 1\n\n0",
		"Content-Length: +1\r\n\r\n0", "Other: test\r\n\r\n",
		"Other: " + strings.Repeat("x", maxHeaderBytes),
		"Content-Length: 16\r\n\r\nshort", "Content-Length: 16\r\n",
	} {
		if _, err := run(t, msg); err == nil || errors.Is(err, ErrExitBeforeShutdown) {
			t.Fatalf("failed to report invalid frame (len %d): %v", len(msg), err)
		}
	}
}

func TestOversizedEditInvalidatesSnapshotAndAllowsRecovery(t *testing.T) {
	oversized := fmt.Sprintf(`[{"text":%q}]`, strings.Repeat("x", maxDocumentBytes+1))
	input := request("1", "initialize", "{}") +
		open(1, "public fn() {\nreturn 1;\n}\n") +
		change(2, oversized) + formatRequest("2", 4, true) +
		change(3, `[{"text":"public fn() {\nreturn 2;\n}\n"}]`) + formatRequest("3", 4, true) +
		request("4", "shutdown", "") + request("", "exit", "")
	replies, err := run(t, input)
	if err != nil || len(replies) != 4 || string(replies[1].Result) != "[]" || !bytes.Contains(replies[2].Result, []byte(`"newText":"    "`)) {
		t.Fatalf("replies=%+v err=%v", replies, err)
	}
}
