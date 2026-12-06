// Package pawnlsp implements a minimal Pawn language server over stdio.
package pawnlsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

const (
	maxDocumentBytes  = 256 << 10
	maxWorkspaceBytes = 4 << 20
	maxDocuments      = 32
	maxURIBytes       = 4096
)

var ErrExitBeforeShutdown = errors.New("LSP connection ended before shutdown")

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	// A pointer distinguishes an explicit JSON null result from no result.
	Result *any      `json:"result,omitempty"`
	Error  *rpcError `json:"error,omitempty"`
}

type document struct {
	version        int32
	text           string
	revision       uint64
	fixDiagnostics map[documentRange]diagnostic
}

type server struct {
	initialized         bool
	diagnosticVersions  bool
	hierarchicalSymbols bool
	knownSymbolKinds    [27]bool
	customSymbolKinds   bool
	quickFixes          bool
	lastRevision        uint64
	lint                *pawnlint.Engine
	shutdown            bool
	docs                map[string]document
	bytes               int
}

// Serve handles framed JSON-RPC requests serially, never reads a document from
// disk, and returns after exit or disconnect. A disconnect without shutdown
// is reported as an error so the command can exit nonzero.
func Serve(in io.Reader, out io.Writer) error {
	lint, err := newDiagnosticEngine()
	if err != nil {
		return err
	}
	s := server{docs: map[string]document{}, lint: lint}
	r, w := bufio.NewReaderSize(in, maxHeaderBytes), bufio.NewWriter(out)
	for {
		raw, err := readMessage(r)
		if err == io.EOF {
			return s.exit()
		}
		if err != nil {
			return err
		}
		reply, exit := s.handle(raw)
		if exit {
			return s.exit()
		}
		if reply != nil {
			if err := writeMessage(w, reply); err != nil {
				return err
			}
		}
	}
}

func (s *server) exit() error {
	if !s.shutdown {
		return ErrExitBeforeShutdown
	}
	return nil
}

func fail(id json.RawMessage, code int, text string) *response {
	if id == nil {
		id = json.RawMessage("null")
	}
	return &response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: text}}
}

func ok(id json.RawMessage, payload any) *response {
	return &response{JSONRPC: "2.0", ID: id, Result: &payload}
}

func object(raw json.RawMessage, dst any) bool {
	raw = bytes.TrimSpace(raw)
	return len(raw) != 0 && raw[0] == '{' && json.Unmarshal(raw, dst) == nil
}

func validID(id json.RawMessage) bool {
	if id == nil || bytes.Equal(id, []byte("null")) || id[0] == '"' {
		return true
	}
	// LSP RequestMessage permits string or integer IDs. Validate the token
	// without converting it through a temporary floating point value.
	id = bytes.TrimPrefix(id, []byte("-"))
	if len(id) == 0 {
		return false
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func (s *server) handle(raw []byte) (any, bool) {
	var m message
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return fail(nil, -32700, "Parse error"), false
	}
	if !object(raw, &m) || m.JSONRPC != "2.0" || m.Method == "" || !validID(m.ID) {
		return fail(nil, -32600, "Invalid Request"), false
	}
	if m.ID == nil {
		if m.Method == "exit" {
			return nil, true
		}
		if s.initialized && !s.shutdown {
			return s.notify(m), false
		}
		return nil, false
	}
	switch {
	case s.shutdown:
		return fail(m.ID, -32600, "Server has shut down"), false
	case m.Method == "initialize":
		if s.initialized {
			return fail(m.ID, -32600, "Server is already initialized"), false
		}
		var p struct {
			Capabilities struct {
				TextDocument struct {
					PublishDiagnostics struct {
						VersionSupport bool `json:"versionSupport"`
						DataSupport    bool `json:"dataSupport"`
					} `json:"publishDiagnostics"`
					DocumentSymbol struct {
						Hierarchical bool `json:"hierarchicalDocumentSymbolSupport"`
						SymbolKind   struct {
							ValueSet []int `json:"valueSet"`
						} `json:"symbolKind"`
					} `json:"documentSymbol"`
					CodeAction struct {
						LiteralSupport *struct {
							CodeActionKind struct {
								ValueSet []string `json:"valueSet"`
							} `json:"codeActionKind"`
						} `json:"codeActionLiteralSupport"`
					} `json:"codeAction"`
				} `json:"textDocument"`
				Workspace struct {
					WorkspaceEdit struct {
						DocumentChanges bool `json:"documentChanges"`
					} `json:"workspaceEdit"`
				} `json:"workspace"`
			} `json:"capabilities"`
		}
		if !object(m.Params, &p) {
			return fail(m.ID, -32602, "Invalid initialize parameters"), false
		}
		s.initialized = true
		d := p.Capabilities.TextDocument
		s.diagnosticVersions = d.PublishDiagnostics.VersionSupport
		s.hierarchicalSymbols = d.DocumentSymbol.Hierarchical
		for _, kind := range d.DocumentSymbol.SymbolKind.ValueSet {
			if kind > 0 && kind < len(s.knownSymbolKinds) {
				s.knownSymbolKinds[kind] = true
				s.customSymbolKinds = true
			}
		}
		literal := d.CodeAction.LiteralSupport
		s.quickFixes = d.PublishDiagnostics.DataSupport && p.Capabilities.Workspace.WorkspaceEdit.DocumentChanges &&
			literal != nil && permitsQuickFix(literal.CodeActionKind.ValueSet)
		capabilities := map[string]any{
			"positionEncoding": "utf-16",
			"textDocumentSync": map[string]any{
				"openClose": true,
				"change":    1, // Full, not incremental
			},
			"documentFormattingProvider": true,
			"definitionProvider":         true,
			"documentSymbolProvider":     true,
			"hoverProvider":              true,
		}
		if s.quickFixes {
			capabilities["codeActionProvider"] = map[string][]string{"codeActionKinds": {quickFixKind}}
		}
		return ok(m.ID, map[string]any{
			"capabilities": capabilities,
			"serverInfo":   map[string]string{"name": "pawnls"},
		}), false
	case !s.initialized:
		return fail(m.ID, -32002, "Server not initialized"), false
	case m.Method == "shutdown":
		s.shutdown = true
		return ok(m.ID, nil), false
	case m.Method == "textDocument/definition" || m.Method == "textDocument/hover":
		return s.navigate(m), false
	case m.Method == "textDocument/documentSymbol":
		return s.documentSymbols(m), false
	case m.Method == "textDocument/codeAction" && s.quickFixes:
		return s.codeAction(m), false
	case m.Method == "textDocument/formatting":
		return s.format(m), false
	default:
		return fail(m.ID, -32601, "Method not found"), false
	}
}

func validURI(uri string) bool { return len(uri) > 0 && len(uri) <= maxURIBytes }

func (s *server) notify(m message) any {
	switch m.Method {
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI     string  `json:"uri"`
				Version *int32  `json:"version"`
				Text    *string `json:"text"`
			} `json:"textDocument"`
		}
		if object(m.Params, &p) {
			d := p.TextDocument
			if _, exists := s.docs[d.URI]; !exists && d.Version != nil && d.Text != nil {
				if s.put(d.URI, *d.Version, *d.Text) {
					return s.publishDiagnostics(d.URI, d.Version, *d.Text)
				}
				if validURI(d.URI) && len(s.docs) < maxDocuments {
					s.docs[d.URI] = document{version: *d.Version}
				}
			}
		}
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI     string `json:"uri"`
				Version *int32 `json:"version"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Range       json.RawMessage `json:"range"`
				RangeLength json.RawMessage `json:"rangeLength"`
				Text        *string         `json:"text"`
			} `json:"contentChanges"`
		}
		if !object(m.Params, &p) {
			return nil
		}
		d := p.TextDocument
		old, exists := s.docs[d.URI]
		if !exists || d.Version == nil || *d.Version <= old.version {
			return nil
		}
		if len(p.ContentChanges) == 1 {
			change := p.ContentChanges[0]
			if change.Text != nil && change.Range == nil && change.RangeLength == nil &&
				s.put(d.URI, *d.Version, *change.Text) {
				return s.publishDiagnostics(d.URI, d.Version, *change.Text)
			}
		}
		// Don't answer formatting with ranges from a stale document.
		// Retain the newest version; a smaller full snapshot can recover.
		s.docs[d.URI] = document{version: *d.Version}
		s.bytes -= len(old.text)
		return s.publishDiagnostics(d.URI, d.Version, "")
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if object(m.Params, &p) {
			uri := p.TextDocument.URI
			if old, exists := s.docs[uri]; exists {
				s.bytes -= len(old.text)
				delete(s.docs, uri)
				return s.publishDiagnostics(uri, nil, "")
			}
		}
	}
	return nil
}

// Store only bounded source text. notify invalidates a prior snapshot when
// a newer full text doesn't fit or can't be used.
func (s *server) put(uri string, version int32, text string) bool {
	if !validURI(uri) || len(text) > maxDocumentBytes || strings.ContainsRune(text, 0) {
		return false
	}
	old, exists := s.docs[uri]
	total := s.bytes - len(old.text) + len(text)
	if total > maxWorkspaceBytes || !exists && len(s.docs) >= maxDocuments {
		return false
	}
	s.bytes = total
	s.lastRevision++
	s.docs[uri] = document{version: version, text: text, revision: s.lastRevision}
	return true
}
