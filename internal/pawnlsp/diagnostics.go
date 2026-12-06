package pawnlsp

import (
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/wopox1337/go-amxx-compiler/internal/pawnlint"
)

const (
	maxDiagnosticSourceBytes  = 64 << 10
	maxPublishedDiagnostics   = 128
	maxDiagnosticMessageBytes = 512
)

type diagnostic struct {
	Range    documentRange   `json:"range"`
	Severity int             `json:"severity"`
	Code     pawnlint.RuleID `json:"code"`
	Source   string          `json:"source"`
	Message  string          `json:"message"`
	Data     *fixContext     `json:"data,omitempty"`
}

type diagnosticsNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  struct {
		URI         string       `json:"uri"`
		Version     *int32       `json:"version,omitempty"`
		Diagnostics []diagnostic `json:"diagnostics"`
	} `json:"params"`
}

func newDiagnosticEngine() (*pawnlint.Engine, error) {
	return pawnlint.New(pawnlint.Config{Rules: map[pawnlint.RuleID]pawnlint.Severity{
		pawnlint.UnusedPrivateStock:       pawnlint.Warning,
		pawnlint.ParameterShadowsFunction: pawnlint.Warning,
		pawnlint.UnreachableAfterBranch:   pawnlint.Warning,
		pawnlint.RepeatedTagCast:          pawnlint.Warning,
	}})
}

// The URI remains an opaque document identity. Only its parsed extension is
// used to select a synthetic lint path; it is never opened or fetched.
func diagnosticPath(uri string) string {
	u, err := url.Parse(uri)
	if err == nil && strings.EqualFold(path.Ext(u.Path), ".sma") {
		return "buffer.sma"
	}
	return "buffer.inc"
}

func (s *server) publishDiagnostics(uri string, version *int32, source string) diagnosticsNotification {
	n := diagnosticsNotification{JSONRPC: "2.0", Method: "textDocument/publishDiagnostics"}
	n.Params.URI = uri
	if s.diagnosticVersions {
		n.Params.Version = version
	}
	n.Params.Diagnostics = []diagnostic{}
	if source == "" || len(source) > maxDiagnosticSourceBytes {
		return n
	}
	findings, err := s.lint.Analyze(pawnlint.File{Path: diagnosticPath(uri), Source: []byte(source)})
	if err != nil {
		return n // Do not retain earlier diagnostics for an unanalyzable snapshot.
	}
	n.Params.Diagnostics = diagnosticsFor(source, findings)
	if s.quickFixes && diagnosticPath(uri) == "buffer.sma" {
		d := s.docs[uri]
		d.fixDiagnostics = nil
		for i := range n.Params.Diagnostics {
			item := &n.Params.Diagnostics[i]
			if item.Code != pawnlint.RepeatedTagCast {
				continue
			}
			if d.fixDiagnostics == nil {
				d.fixDiagnostics = make(map[documentRange]diagnostic)
			}
			item.Data = &fixContext{Revision: d.revision, Version: d.version}
			d.fixDiagnostics[item.Range] = *item
		}
		s.docs[uri] = d
	}
	return n
}

func diagnosticsFor(source string, findings []pawnlint.Finding) []diagnostic {
	findings = findings[:min(len(findings), maxPublishedDiagnostics)]
	// Findings are sorted by start; their spans can overlap. Convert all
	// endpoints in offset order to traverse the source no more than once.
	offsets := make([]int, 0, len(findings)*2)
	for _, finding := range findings {
		offsets = append(offsets, finding.Start.Offset, finding.End.Offset)
	}
	slices.Sort(offsets)
	positions := make(map[int]position, len(offsets))
	cursor := positionCursor{source: source}
	for _, offset := range slices.Compact(offsets) {
		if cursor.advance(offset) {
			positions[offset] = cursor.pos
		}
	}
	out := make([]diagnostic, 0, len(findings))
	for _, finding := range findings {
		start, validStart := positions[finding.Start.Offset]
		end, validEnd := positions[finding.End.Offset]
		if !validStart || !validEnd || finding.Start.Offset >= finding.End.Offset {
			continue
		}
		var severity int
		switch finding.Severity {
		case pawnlint.Error:
			severity = 1
		case pawnlint.Warning:
			severity = 2
		case pawnlint.Info:
			severity = 3
		default:
			continue
		}
		d := diagnostic{Severity: severity, Code: finding.Rule, Source: "pawnlint", Message: truncateDiagnosticMessage(finding.Message)}
		d.Range.Start, d.Range.End = start, end
		out = append(out, d)
	}
	return out
}

func truncateDiagnosticMessage(message string) string {
	if len(message) <= maxDiagnosticMessageBytes {
		return message
	}
	const ellipsis = "…"
	end := maxDiagnosticMessageBytes - len(ellipsis)
	for !utf8.RuneStart(message[end]) {
		end--
	}
	return message[:end] + ellipsis
}
