package pawnlint

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const StockAMXX1105490 = "amxx-1.10.0.5490"

// StockIncludes is optional proof supplied by an embedding caller. It must
// read the exact source the compiler would select for an include, in
// order (not a copy from a different include search path). The name passed
// to ReadResolved ends in .inc. The analyzer never opens a file.
// NoImplicitPrefix additionally asserts that the compiler has no implicit
// prefix include (-p/default.inc) or external text macro preamble.
type StockIncludes struct {
	SDK              string
	NoImplicitPrefix bool
	ReadResolved     func(name string) ([]byte, bool)
	// NoExternalSymbols additionally asserts no command-line or injected
	// preprocessor symbols. Required for SDK symbol binding, not stock flow.
	NoExternalSymbols bool
	// NoLocalShadows asserts that relative lookup cannot replace any
	// verified include. Leave false when working-directory contents or
	// resolution precedence are unknown, as in the standalone CLI.
	NoLocalShadows bool
}

func verifiedStockFlow(root *syntax.Tree, opts syntax.ParseOptions, sdk *StockIncludes) bool {
	if sdk == nil || sdk.SDK != StockAMXX1105490 || !sdk.NoImplicitPrefix || sdk.ReadResolved == nil ||
		opts.InitialEscape != 0 && opts.InitialEscape != '^' {
		return false
	}
	return proveStockFlowWithProject(root, sdk.ReadResolved, stock1105490, sdk.NoLocalShadows, nil, sdk.NoExternalSymbols)
}

func proveStockFlow(root *syntax.Tree, read func(string) ([]byte, bool), hashes map[string][]string, local bool) bool {
	return proveStockFlowWithProject(root, read, hashes, local, nil, false)
}

func proveStockFlowWithProject(root *syntax.Tree, read func(string) ([]byte, bool), hashes map[string][]string, local bool, project map[string]*syntax.Tree, noExternalSymbols bool) bool {
	// Built-in text substitutions inserted by the pinned compiler.
	prefixes := map[string]bool{"__DATE__": true, "__TIME__": true, "__FILE__": true, "__BINARY__": true}
	seen := map[string]bool{}
	total := 0
	charsmaxDefinitions, stockCharsmax := 0, false
	var verify func(string) bool
	verify = func(name string) bool {
		if seen[name] {
			return true
		}
		allowedHashes := hashes[name]
		if len(allowedHashes) == 0 {
			allowedHashes = compatiblePackageHeaders[name]
		}
		if len(seen) >= 64 || len(allowedHashes) == 0 {
			return false
		}
		buf, ok := read(name)
		if !ok || len(buf) > 512<<10 || len(buf) > 1<<20-total {
			return false
		}
		total += len(buf)
		sum := sha256.Sum256(buf)
		want := hex.EncodeToString(sum[:])
		matches := false
		for _, allowed := range allowedHashes {
			matches = matches || allowed == want
		}
		if !matches {
			return false
		}
		seen[name] = true
		header := syntax.Lex(name, buf, syntax.Options{})
		for _, d := range header.Directives {
			words := directiveWords(header, d)
			switch d.Name {
			case "include":
				dep, ok := stockPath(header, d, local)
				if !ok || !verify(dep) {
					return false
				}
			case "define":
				if len(words) < 3 {
					return false
				}
				n := 0
				for n < len(words[2]) && macroWord(words[2][n]) {
					n++
				}
				if n == 0 || !macroLetter(words[2][0]) {
					return false
				}
				prefix := words[2][:n]
				prefixes[prefix] = true
				if prefix == "charsmax" {
					charsmaxDefinitions++
					// Both identity and replacement come from the already
					// verified header; never assume a matching name is safe.
					stockCharsmax = stockCharsmax || name == "string_const.inc" &&
						strings.TrimSpace(string(header.Source[d.Start:d.End])) == "#define charsmax(%1) (sizeof(%1)-1)"
				}
			case "undef":
				if len(words) >= 3 && words[2] == "charsmax" {
					charsmaxDefinitions++
				}
			case "if", "elseif", "else", "endif", "endinput":
				// Visit every arm, even if a guard would suppress this
				// directive. Never remove a macro from the proof set.
			case "pragma":
				if len(words) < 3 {
					return false
				}
				switch words[2] {
				case "rational", "deprecated":
				case "loadlib", "reqlib", "library":
					// These exact SDK headers register runtime library
					// requirements; these pragmas do not change parsing modes.
					if len(words) != 4 || !verifiedLibraryPragma(name, words[2], words[3]) {
						return false
					}
				default:
					return false
				}
			default:
				return false
			}
		}
		return true
	}

	// Stock-only dependencies must form the root preamble. Never use this
	// proof for root branches, root macros, mode changes, or late includes.
	items := root.Lexed.Items
	i := 0
	for _, d := range root.Lexed.Directives {
		if d.Continued {
			return false
		}
		for ; i < len(items) && items[i].Start < d.Start; i++ {
			if !items[i].Kind.IsTrivia() {
				return false
			}
		}
		words := directiveWords(root.Lexed, d)
		switch d.Name {
		case "include":
			if project[quotedMixedFormatPath(words)] == nil {
				name, ok := stockPath(root.Lexed, d, local)
				if !ok || !verify(name) {
					return false
				}
			}
		case "pragma":
			if len(words) != 4 {
				return false
			}
			switch words[2] {
			case "semicolon":
				if words[3] != "0" && words[3] != "1" {
					return false
				}
			case "tabsize":
				for _, c := range words[3] {
					if c < '0' || c > '9' {
						return false
					}
				}
			default:
				return false
			}
		default:
			return false
		}
		for ; i < len(items) && items[i].Start < d.End; i++ {
		}
	}
	if len(seen) == 0 {
		return false
	}

	allowCharsmax := noExternalSymbols && charsmaxDefinitions == 1 && stockCharsmax && !prefixes["sizeof"]
	if !stockMacroFree(root.Lexed, items[i:], prefixes, allowCharsmax) {
		return false
	}
	for _, dep := range project {
		if !stockMacroFree(dep.Lexed, dep.Lexed.Items, prefixes, false) {
			return false
		}
	}
	return true
}

func stockMacroFree(src syntax.Result, items []syntax.Item, prefixes map[string]bool, allowCharsmax bool) bool {
	for i, item := range items {
		if item.Flags&syntax.Malformed != 0 || item.Kind == syntax.Unknown ||
			item.Kind == syntax.LineContinuation || item.Kind == syntax.BlockComment {
			return false
		}
		if item.Kind.IsTrivia() || item.Kind == syntax.String || item.Kind == syntax.Character {
			continue
		}
		// Match the pinned scanner's alphabetic prefixes, including
		// alpha suffixes in numeric tokens (e.g. xF in 0xF).
		if allowCharsmax && item.Kind == syntax.Identifier &&
			string(src.Bytes(item.Span)) == "charsmax" && simpleCharsmax(src, items[i+1:]) {
			continue
		}
		if containsMacroPrefix(src.Bytes(item.Span), prefixes) {
			return false
		}
	}
	return true
}

// Only a single bare identifier can reach the pinned pattern. Its token
// is still checked by the main loop, including for other macro prefixes.
func simpleCharsmax(src syntax.Result, trailing []syntax.Item) bool {
	index := 0
	for _, t := range trailing {
		if t.Kind == syntax.Whitespace {
			continue
		}
		switch index {
		case 0:
			if string(src.Bytes(t.Span)) != "(" {
				return false
			}
		case 1:
			if t.Kind != syntax.Identifier {
				return false
			}
		case 2:
			return string(src.Bytes(t.Span)) == ")"
		}
		index++
	}
	return false
}

func verifiedLibraryPragma(header, pragma, library string) bool {
	switch header {
	case "reapi.inc":
		return library == "reapi"
	case "hl_wpnmod.inc":
		return library == "weaponmod"
	case "EnvironmentVariables.inc":
		return library == "environmentvariables"
	case "addtofullpack_manager.inc":
		return pragma != "library" && library == "addtofullpack_manager"
	case "easy_http.inc", "easy_http_json.inc":
		return pragma != "library" && library == "easy_http"
	case "fakemeta.inc":
		return pragma != "library" && library == "fakemeta"
	case "hamsandwich.inc":
		return pragma != "library" && library == "hamsandwich"
	}
	return false
}

func directiveTokens(src syntax.Result, d syntax.Directive) []syntax.Item {
	start := sort.Search(len(src.Items), func(i int) bool { return src.Items[i].Start >= d.Start })
	var tokens []syntax.Item
	for _, t := range src.Items[start:] {
		if t.Start >= d.End {
			break
		}
		if !t.Kind.IsTrivia() {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

func directiveWords(src syntax.Result, d syntax.Directive) []string {
	var words []string
	for _, t := range directiveTokens(src, d) {
		words = append(words, string(src.Bytes(t.Span)))
	}
	return words
}

func stockPath(src syntax.Result, d syntax.Directive, local bool) (string, bool) {
	t := directiveTokens(src, d)
	if d.Continued || len(t) < 3 {
		return "", false
	}
	// Take exact contiguous bytes; do not join tokens in <amx modx>.
	operand := src.Source[t[2].Start:t[len(t)-1].End]
	var name string
	switch {
	case len(operand) >= 3 && operand[0] == '<' && operand[len(operand)-1] == '>':
		name = string(operand[1 : len(operand)-1])
	case local && len(operand) >= 3 && operand[0] == '"' && operand[len(operand)-1] == '"':
		name = string(operand[1 : len(operand)-1])
	case local:
		name = string(operand)
	default:
		return "", false
	}
	if name == "" || len(name) > 64 {
		return "", false
	}
	for i := range name {
		c := name[i]
		if !macroWord(c) && c != '.' && c != '-' {
			return "", false
		}
	}
	if !strings.HasSuffix(name, ".inc") {
		name += ".inc"
	}
	return name, true
}

func macroLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c == '@'
}
func macroWord(c byte) bool { return macroLetter(c) || c >= '0' && c <= '9' }
func containsMacroPrefix(raw []byte, prefixes map[string]bool) bool {
	for i := 0; i < len(raw); {
		if !macroLetter(raw[i]) {
			i++
			continue
		}
		j := i + 1
		for j < len(raw) && macroWord(raw[j]) {
			j++
		}
		if prefixes[string(raw[i:j])] {
			return true
		}
		i = j
	}
	return false
}
