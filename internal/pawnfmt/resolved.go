package pawnfmt

import (
	"bytes"
	"encoding/hex"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/stockamxx"
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

// IncludeSnapshot is evidence from the exact selected virtual compiler
// workspace. SDKDigests contains lower-case SHA-256 digests of the raw
// files in its SDK include root. WorkspacePaths contains every file path
// visible to the virtual workspace, including the active source filename.
// Neither list may omit a candidate because it is not open in the editor.
// This is an opt-in for the normal virtual search (workspace before SDK),
// with no alternative prefix file or hidden includes injected by the caller.
type IncludeSnapshot struct {
	SDKDigests     map[string]string
	WorkspacePaths []string
}

// IncludeProof retains verified workspace path membership. Its zero value
// proves nothing. Reuse it for unchanged SDK, workspace and compiler mode
// snapshots; rebuild the proof after file creation, deletion or renaming.
type IncludeProof struct {
	sources map[string]struct{}
}

// VerifyIncludes authenticates the known SDK include closure and checks for
// possible shadows. This is separate from formatting to avoid repeating the
// manifest check for multiple files under the same compiler snapshot.
func VerifyIncludes(snapshot IncludeSnapshot) IncludeProof {
	if len(snapshot.WorkspacePaths) > maxSnapshotPaths || len(snapshot.SDKDigests) > maxSnapshotPaths {
		return IncludeProof{}
	}
	for name, digest := range amxx5490Closure {
		got := snapshot.SDKDigests[name]
		if got != digest && (name != "amxmodx_version.inc" || got != stockamxx.PlaygroundVersionSHA256) {
			return IncludeProof{}
		}
	}
	sources := make(map[string]struct{}, len(snapshot.WorkspacePaths))
	for _, name := range snapshot.WorkspacePaths {
		if !snapshotPath(name) || couldShadow(name) {
			return IncludeProof{}
		}
		sources[name] = struct{}{}
	}
	for name, digest := range snapshot.SDKDigests {
		if !snapshotPath(name) || len(digest) != 64 {
			return IncludeProof{}
		}
		if _, ok := amxx5490Closure[name]; !ok {
			if couldShadow(name) {
				return IncludeProof{}
			}
			if _, err := hex.DecodeString(digest); err != nil {
				return IncludeProof{}
			}
		}
	}
	return IncludeProof{sources: sources}
}

// FormatResolved may indent after a leading, verified AMXX SDK include.
// Missing or ambiguous evidence falls back to Format. No files are opened and
// no resolver callbacks are invoked.
func FormatResolved(name string, source []byte, opts Options, snapshot IncludeSnapshot) (Result, error) {
	return FormatVerified(name, source, opts, VerifyIncludes(snapshot))
}

// FormatVerified is FormatResolved with a reusable proof for the same
// immutable include snapshot.
func FormatVerified(name string, source []byte, opts Options, proof IncludeProof) (Result, error) {
	if _, ok := proof.sources[name]; !ok || (opts.Parse.InitialEscape != 0 && opts.Parse.InitialEscape != '^') || opts.Parse.StrictSemicolons {
		return Format(name, source, opts)
	}
	return format(name, source, opts, true)
}

const maxSnapshotPaths = 4096

func snapshotPath(path string) bool {
	return len(path) <= 240 && fs.ValidPath(path) && path != "." && !strings.ContainsAny(path, "\\\x00\r\n:\"=")
}

var possibleShadowNames = func() map[string]struct{} {
	out := make(map[string]struct{})
	for _, extension := range [...]string{"", ".inc", ".p", ".pawn"} {
		out["default"+extension] = struct{}{}
		out["default.inc"+extension] = struct{}{}
		for inc := range amxx5490Closure {
			out[strings.TrimSuffix(inc, ".inc")+extension] = struct{}{}
			out[inc+extension] = struct{}{}
		}
	}
	return out
}()

func couldShadow(name string) bool {
	// Deny collisions in every workspace directory, regardless of its
	// search rank. Treat case variants conservatively too.
	_, exists := possibleShadowNames[strings.ToLower(path.Base(name))]
	return exists
}

// Keep the opt-in useful for metadata constants but do not attempt to model
// user-defined pattern macros, stringization, continuations, or directives
// whose option name could itself be supplied by a macro.
var simpleDefine = regexp.MustCompile(`^#define[ \t]+([A-Za-z_][A-Za-z0-9_]*)[ \t]+("[^"\\^\r\n]*"|[0-9]+)([ \t]*//[^\r\n]*)?[ 	\r\n]*$`)

func knownPragma(line []byte) bool {
	words := bytes.Fields(line)
	if len(words) < 2 || string(words[0]) != "#pragma" {
		return false
	}
	switch string(words[1]) {
	case "ctrlchar":
		if len(words) == 2 {
			return true
		}
		if len(words) == 3 {
			switch string(words[2]) {
			case "94", "92", "0x5e", "0x5E", "0x5c", "0x5C":
				return true
			}
		}
	case "semicolon":
		return len(words) == 3 && (string(words[2]) == "0" || string(words[2]) == "1")
	}
	return false
}

func verifiedMirror(lex syntax.Result) []byte {
	// Only the first significant item may be this include. In particular,
	// don't assume prior #if, #define, #pragma, or optional includes ran.
	if len(lex.Directives) == 0 || bytes.IndexByte(lex.Source, 0) >= 0 {
		return nil
	}
	first := lex.Directives[0]
	if first.Name != "include" || first.Continued {
		return nil
	}
	for _, item := range lex.Items {
		if item.Kind.IsTrivia() {
			continue
		}
		if item.Kind != syntax.DirectiveMarker || item.Start != first.Start {
			return nil
		}
		break
	}

	line := lex.Bytes(first.Span)
	head, ok := bytes.CutPrefix(line, []byte("#include"))
	if !ok || len(head) == 0 || !bytes.ContainsRune([]byte(" \t"), rune(head[0])) {
		return nil
	}
	tail := bytes.Trim(head, " \t\r\n")
	if rest, ok := bytes.CutPrefix(tail, []byte("<amxmodx>")); ok {
		tail = rest
	} else if rest, ok := bytes.CutPrefix(tail, []byte("<amxmodx.inc>")); ok {
		tail = rest
	} else {
		return nil
	}
	if tail = bytes.Trim(tail, " \t\r\n"); len(tail) != 0 && !bytes.HasPrefix(tail, []byte("//")) {
		return nil
	}

	for _, d := range lex.Directives[1:] {
		line := lex.Bytes(d.Span)
		switch d.Name {
		case "pragma":
			if d.Continued || !knownPragma(line) {
				return nil
			}
		case "define":
			parts := simpleDefine.FindSubmatch(line)
			if d.Continued || len(parts) == 0 || bytes.Equal(parts[1], []byte("ctrlchar")) ||
				bytes.Equal(parts[1], []byte("semicolon")) {
				return nil
			}
		case "undef":
			return nil
		}
	}
	// The SDK effect was proven to preserve the incoming lexical state.
	// For CST analysis only, substitute a same-length inert directive.
	// Its payload, comments, line position and all following byte offsets
	// remain unchanged. The actual include is never an edit candidate.
	view := bytes.Clone(lex.Source)
	copy(view[first.Start+1:], "pragma ")
	return view
}
