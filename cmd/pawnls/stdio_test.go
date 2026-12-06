package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// The command-level test is independent of pawnlsp's framing helpers. It
// drives a real subprocess in the same request/response order as an editor.
type editorWire struct {
	t          *testing.T
	stdin      io.WriteCloser
	stdout     *bufio.Reader
	requests   bytes.Buffer
	transcript bytes.Buffer
	cmd        *exec.Cmd
	stderr     *bytes.Buffer
	waited     bool
}

type editorMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type editorPosition struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type editorRange struct {
	Start editorPosition `json:"start"`
	End   editorPosition `json:"end"`
}

func launchEditorServer(t *testing.T, argv []string, cwd string) *editorWire {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = cwd
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	w := &editorWire{t: t, stdin: stdin, stdout: bufio.NewReader(stdout), cmd: cmd, stderr: stderr}
	t.Cleanup(func() {
		cancel()
		if !w.waited {
			_ = cmd.Wait()
			if stderr.Len() != 0 {
				t.Logf("server stderr: %s", stderr.String())
			}
		}
	})
	return w
}

func (w *editorWire) send(id *int, method string, params any) {
	w.t.Helper()
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if id != nil {
		msg["id"] = *id
	}
	if params != nil {
		msg["params"] = params
	}
	body, err := json.Marshal(msg)
	if err != nil {
		w.t.Fatal(err)
	}
	frame := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
	if _, err := io.WriteString(w.stdin, frame); err != nil {
		w.t.Fatalf("send %s: %v", method, err)
	}
	w.requests.WriteString(frame)
}

func (w *editorWire) receive() editorMessage {
	w.t.Helper()
	line, err := w.stdout.ReadSlice('\n')
	if err != nil {
		w.t.Fatalf("read Content-Length: %v", err)
	}
	const prefix, suffix = "Content-Length: ", "\r\n"
	header := string(line)
	if !strings.HasPrefix(header, prefix) || !strings.HasSuffix(header, suffix) {
		w.t.Fatalf("stdout is not framed LSP: %q", header)
	}
	size, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(header, prefix), suffix))
	if err != nil || size < 1 || size > 2<<20 {
		w.t.Fatalf("invalid frame size %q: %v", header, err)
	}
	end, err := w.stdout.ReadSlice('\n')
	if err != nil || string(end) != suffix {
		w.t.Fatalf("expected blank header separator: %q %v", end, err)
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(w.stdout, body); err != nil {
		w.t.Fatalf("read %d-byte body: %v", size, err)
	}
	w.transcript.WriteString(header)
	w.transcript.WriteString(suffix)
	w.transcript.Write(body)
	msg := decodeEditor[editorMessage](w.t, body)
	if msg.JSONRPC != "2.0" {
		w.t.Fatalf("invalid JSON-RPC response: %q", body)
	}
	return msg
}

func (w *editorWire) request(id int, method string, params any) json.RawMessage {
	w.t.Helper()
	w.send(&id, method, params)
	got := w.receive()
	if got.ID == nil || *got.ID != id || got.Method != "" || got.Error != nil || got.Result == nil {
		w.t.Fatalf("%s reply: %+v", method, got)
	}
	return got.Result
}

func (w *editorWire) diagnostics() editorDiagnostics {
	w.t.Helper()
	got := w.receive()
	if got.ID != nil || got.Method != "textDocument/publishDiagnostics" || got.Result != nil || got.Error != nil {
		w.t.Fatalf("expected push diagnostics, got %+v", got)
	}
	return decodeEditor[editorDiagnostics](w.t, got.Params)
}

func (w *editorWire) finish() {
	w.t.Helper()
	if got := w.request(90, "shutdown", nil); string(got) != "null" {
		w.t.Fatalf("shutdown result: %s", got)
	}
	w.send(nil, "exit", nil)
	if err := w.stdin.Close(); err != nil {
		w.t.Fatal(err)
	}
	if b, err := w.stdout.ReadByte(); err != io.EOF {
		w.t.Fatalf("unexpected stdout after exit (first byte %q): %v", b, err)
	}
	err := w.cmd.Wait()
	w.waited = true
	if err != nil || w.stderr.Len() != 0 {
		w.t.Fatalf("exit: %v, stderr=%q", err, w.stderr.String())
	}
}

func decodeEditor[T any](t *testing.T, body json.RawMessage) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("decode: %v; body=%s", err, body)
	}
	return result
}

type editorDiagnostics struct {
	URI         string            `json:"uri"`
	Version     *int              `json:"version"`
	Diagnostics []json.RawMessage `json:"diagnostics"`
}

func utf16Columns(s string) int { return len(utf16.Encode([]rune(s))) }

func editorSpan(t *testing.T, source string, line int, fragment string, last bool) editorRange {
	t.Helper()
	row := strings.Split(source, "\r\n")[line]
	off := strings.Index(row, fragment)
	if last {
		off = strings.LastIndex(row, fragment)
	}
	if off < 0 {
		t.Fatalf("missing fixture fragment %q on line %d", fragment, line)
	}
	start := utf16Columns(row[:off])
	return editorRange{editorPosition{line, start}, editorPosition{line, start + utf16Columns(fragment)}}
}

const wireSource = "#pragma semicolon 1\r\n" +
	"enum Badge:BadgeCount { Bronze };\r\n" +
	"public plugin_init() {\r\n" +
	" new Badge:tagged = Badge:1;\r\n" +
	" return _:/* я🐱 */ Badge:Badge:tagged;\r\n" +
	"}\r\n"

func runEditorTranscript(t *testing.T, argv []string, cwd, uri string) (input, output []byte) {
	t.Helper()
	w := launchEditorServer(t, argv, cwd)
	const clientCaps = `{"capabilities":{
		"workspace":{"workspaceEdit":{"documentChanges":true}},
		"textDocument":{
			"publishDiagnostics":{"versionSupport":true,"dataSupport":true},
			"codeAction":{"codeActionLiteralSupport":{"codeActionKind":{"valueSet":["quickfix"]}}},
			"documentSymbol":{"hierarchicalDocumentSymbolSupport":true,"symbolKind":{"valueSet":[10,12,13,14,22]}}
		}
	}}`
	init := w.request(1, "initialize", json.RawMessage(clientCaps))
	for _, expected := range []string{
		`"positionEncoding":"utf-16"`, `"documentSymbolProvider":true`, `"definitionProvider":true`,
		`"hoverProvider":true`, `"documentFormattingProvider":true`, `"codeActionKinds":["quickfix"]`,
	} {
		if !bytes.Contains(init, []byte(expected)) {
			t.Fatalf("missing %s capability: %s", expected, init)
		}
	}
	w.send(nil, "initialized", map[string]any{})
	txt := map[string]string{"uri": uri}
	buf := map[string]any{"textDocument": txt}
	if got := w.request(2, "textDocument/documentSymbol", buf); string(got) != "[]" {
		t.Fatalf("unopened URI must not be read: %s", got)
	}
	w.send(nil, "textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": uri, "languageId": "pawn", "version": 1, "text": wireSource,
	}})
	pub := w.diagnostics()
	if pub.URI != uri || pub.Version == nil || *pub.Version != 1 || len(pub.Diagnostics) != 1 {
		t.Fatalf("diagnostic publication: %+v", pub)
	}
	type diagnosis struct {
		Code  string      `json:"code"`
		Range editorRange `json:"range"`
	}
	cast := editorSpan(t, wireSource, 4, "Badge:", true)
	if d := decodeEditor[diagnosis](t, pub.Diagnostics[0]); d.Code != "tags.repeated-cast" || d.Range != cast {
		t.Fatalf("diagnostic: %+v; want second cast at %+v", d, cast)
	}
	type symbol struct {
		Name     string   `json:"name"`
		Children []symbol `json:"children"`
	}
	if syms := decodeEditor[[]symbol](t, w.request(3, "textDocument/documentSymbol", buf)); len(syms) != 3 ||
		syms[0].Name != "Badge" || len(syms[0].Children) != 1 || syms[0].Children[0].Name != "Bronze" ||
		syms[2].Name != "plugin_init" {
		t.Fatalf("outline: %+v", syms)
	}
	use := editorSpan(t, wireSource, 4, "tagged", false)
	ref := map[string]any{"textDocument": txt, "position": use.Start}
	type location struct {
		URI   string      `json:"uri"`
		Range editorRange `json:"range"`
	}
	want := location{uri, editorSpan(t, wireSource, 3, "tagged", false)}
	if got := decodeEditor[location](t, w.request(4, "textDocument/definition", ref)); got != want {
		t.Fatalf("definition: %+v; want %+v", got, want)
	}
	type hoverResult struct {
		Contents struct {
			Value string `json:"value"`
		} `json:"contents"`
		Range editorRange `json:"range"`
	}
	if got := decodeEditor[hoverResult](t, w.request(5, "textDocument/hover", ref)); got.Range != use ||
		got.Contents.Value != "Pawn variable: tagged" {
		t.Fatalf("hover: %+v", got)
	}
	type edit struct {
		Range   editorRange `json:"range"`
		NewText string      `json:"newText"`
	}
	edits := decodeEditor[[]edit](t, w.request(6, "textDocument/formatting", map[string]any{
		"textDocument": txt, "options": map[string]any{"tabSize": 2, "insertSpaces": true},
	}))
	if len(edits) != 2 ||
		edits[0] != (edit{editorRange{editorPosition{3, 0}, editorPosition{3, 1}}, "  "}) ||
		edits[1] != (edit{editorRange{editorPosition{4, 0}, editorPosition{4, 1}}, "  "}) {
		t.Fatalf("formatting edits: %+v", edits)
	}
	actionReq := map[string]any{
		"textDocument": txt, "range": editorRange{cast.Start, cast.Start},
		"context": map[string]any{"only": []string{"quickfix"}, "diagnostics": pub.Diagnostics},
	}
	type action struct {
		Kind string `json:"kind"`
		Edit struct {
			DocumentChanges []struct {
				TextDocument struct {
					URI     string `json:"uri"`
					Version int    `json:"version"`
				} `json:"textDocument"`
				Edits []edit `json:"edits"`
			} `json:"documentChanges"`
		} `json:"edit"`
	}
	acts := decodeEditor[[]action](t, w.request(7, "textDocument/codeAction", actionReq))
	if len(acts) != 1 || acts[0].Kind != "quickfix" || len(acts[0].Edit.DocumentChanges) != 1 {
		t.Fatalf("actions: %+v", acts)
	}
	change := acts[0].Edit.DocumentChanges[0]
	if change.TextDocument.URI != uri || change.TextDocument.Version != 1 || len(change.Edits) != 1 ||
		change.Edits[0] != (edit{cast, ""}) {
		t.Fatalf("versioned edit: %+v", change)
	}
	w.send(nil, "textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": uri, "version": 2},
		"contentChanges": []map[string]string{{"text": strings.Replace(wireSource, "Badge:Badge:tagged", "Badge:tagged", 1)}},
	})
	if p := w.diagnostics(); p.URI != uri || p.Version == nil || *p.Version != 2 ||
		p.Diagnostics == nil || len(p.Diagnostics) != 0 {
		t.Fatalf("diagnostics after applying fix in client: %+v", p)
	}
	if got := w.request(8, "textDocument/codeAction", actionReq); string(got) != "[]" {
		t.Fatalf("stale diagnostic got actions: %s", got)
	}
	w.send(nil, "textDocument/didClose", buf)
	if p := w.diagnostics(); p.URI != uri || p.Version != nil || p.Diagnostics == nil || len(p.Diagnostics) != 0 {
		t.Fatalf("close diagnostics: %+v", p)
	}
	w.finish()
	return w.requests.Bytes(), w.transcript.Bytes()
}

// Node WASI may expose the interactive stdin pipe as nonblocking. Replay the
// exact captured transcript through a regular inherited fd 0 instead of
// pretending the Node runner supports an interactive editor session.
func replayWASI(t *testing.T, launcher, module, cwd string, requests []byte) []byte {
	t.Helper()
	f, err := os.CreateTemp(cwd, "lsp-replay-stdin-")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Write(requests); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--no-warnings", launcher, module)
	cmd.Dir, cmd.Stdin = cwd, f
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		t.Fatalf("WASI replay: %v, stderr=%q", err, stderr.String())
	}
	return out
}

func TestPawnLSPExecutableTranscript(t *testing.T) {
	if runtime.GOOS == "wasip1" {
		t.Skip("the client harness needs OS subprocesses")
	}
	cwd := t.TempDir()
	bin := filepath.Join(cwd, "pawnls executable")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build pawnls: %v\n%s", err, out)
	}
	disk := filepath.Join(cwd, "different on disk.sma")
	const sentinel = "public disk_only() { return 0; }\n"
	if err := os.WriteFile(disk, []byte(sentinel), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.ToSlash(disk)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	requests, native := runEditorTranscript(t, []string{bin}, cwd, uri)
	if wasm := os.Getenv("PAWNLS_TEST_WASI_BINARY"); wasm != "" {
		if !filepath.IsAbs(wasm) {
			t.Fatal("PAWNLS_TEST_WASI_BINARY must be an absolute path")
		}
		launcher, err := filepath.Abs("testdata/wasi-stdio.mjs")
		if err != nil {
			t.Fatal(err)
		}
		got := replayWASI(t, launcher, wasm, cwd, requests)
		if !bytes.Equal(native, got) {
			t.Fatalf("different WASI stdio transcript: native=%d bytes WASI=%d bytes", len(native), len(got))
		}
	}
	if got, err := os.ReadFile(disk); err != nil || string(got) != sentinel {
		t.Fatalf("on-disk fixture changed: %q, err=%v", got, err)
	}
	badCtx, badCancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer badCancel()
	bad := exec.CommandContext(badCtx, bin)
	bad.Dir = cwd
	bad.Stdin = strings.NewReader("Content-Length: 1\r\nContent-Length: 1\r\n\r\n0")
	var stdout, stderr bytes.Buffer
	bad.Stdout, bad.Stderr = &stdout, &stderr
	var failed *exec.ExitError
	if err := bad.Run(); !errors.As(err, &failed) || failed.ExitCode() != 1 || badCtx.Err() != nil || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "duplicate LSP Content-Length") {
		t.Fatalf("invalid frame: exit=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
	}
}
