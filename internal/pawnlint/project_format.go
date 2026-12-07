package pawnlint

import (
	"bytes"
	"io/fs"
	"path"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

type projectFormatFacts struct {
	model         *pawn.Analysis
	contracts     map[pawn.FileID]map[syntax.Span]formatSlots
	verifiedStock bool
}

func projectIncludeAliases(files map[string][]byte) map[string][]string {
	// Case-fold aliases also matter on case-insensitive compiler hosts.
	// Keep the index separate from exact path resolution; never resolve
	// to a case variant that would be missing on a case-sensitive host.
	folded := make(map[string][]string, len(files))
	for name := range files {
		key := strings.ToLower(name)
		folded[key] = append(folded[key], name)
	}
	return folded
}

// Analyze only a bounded, closed set of explicitly supplied, local quoted
// include files. This is separate from the stock SDK proof: no other
// SDK-aware rule may consume this result.
func projectFormatBindings(root *syntax.Tree, opts syntax.ParseOptions, files map[string][]byte, folded map[string][]string) *projectFormatFacts {
	if len(root.Lexed.Source) > 64<<10 || !strings.HasSuffix(root.Lexed.Name, ".sma") ||
		opts.InitialEscape != 0 && opts.InitialEscape != '^' ||
		!projectFormatPreamble(root, true) ||
		!bytes.Contains(root.Lexed.Source, []byte("#include")) {
		return nil
	}
	known := make(map[string]map[syntax.Span]formatSlots)
	seen := map[string]bool{}
	total := 0
	model := pawn.Analyze(pawn.Source{Name: root.Lexed.Name, Text: string(root.Lexed.Source)}, pawn.Options{
		InitialEscape: opts.InitialEscape, StrictSemicolons: opts.StrictSemicolons,
		MaxIncludes: 32, MaxIncludeBytes: 512 << 10,
		ResolveInclude: func(req pawn.IncludeRequest) (pawn.Source, bool) {
			if req.Optional || !req.Quoted || !fs.ValidPath(req.Path) ||
				!strings.HasSuffix(req.Path, ".inc") || strings.ContainsAny(req.Path, "\\:\x00") {
				return pawn.Source{}, false
			}
			name := path.Join(path.Dir(req.From), req.Path)
			// Different compiler launchers may search the working or
			// entry directory as well. If the supplied snapshot shows
			// another candidate, don't choose between them.
			for _, candidate := range []string{name, req.Path, path.Join(path.Dir(root.Lexed.Name), req.Path)} {
				for _, match := range folded[strings.ToLower(candidate)] {
					if match != name {
						return pawn.Source{}, false
					}
				}
			}
			text, ok := files[name]
			// Duplicate occurrences may be deliberate and normally need
			// compiler/guard knowledge. Decline rather than deduplicating.
			if !ok || seen[name] || len(seen) >= 32 || len(text) > 64<<10 || len(text) > (512<<10)-total {
				return pawn.Source{}, false
			}
			tree := syntax.Parse(name, text, opts)
			if !projectFormatPreamble(&tree, false) {
				return pawn.Source{}, false
			}
			ctx := newContextWithResolvedModes(&tree, true)
			known[name] = ctx.localFormatContracts()
			seen[name] = true
			total += len(text)
			return pawn.Source{Name: name, Text: string(text)}, true
		},
	})
	if len(model.Includes) == 0 {
		return nil
	}
	for _, inc := range model.Includes {
		if inc.Status != pawn.IncludeLoaded {
			return nil
		}
	}
	resolved := make(map[pawn.FileID]map[syntax.Span]formatSlots)
	for i, file := range model.Files {
		if contracts := known[file.Source.Name]; len(contracts) > 0 {
			resolved[pawn.FileID(i+1)] = contracts
		}
	}
	if len(resolved) == 0 {
		return nil
	}
	return &projectFormatFacts{model: model, contracts: resolved}
}

func projectFormatPreamble(tree *syntax.Tree, root bool) bool {
	if len(tree.Diagnostics) != 0 {
		return false
	}
	for _, diagnostic := range tree.Lexed.Diagnostics {
		// Code after an include can be marked uncertain by the lexer;
		// the complete project proof below disallows lexical mutations.
		if diagnostic.Code != syntax.UncertainEscape {
			return false
		}
	}
	i := 0
	for _, d := range tree.Lexed.Directives {
		if d.Continued {
			return false
		}
		for ; i < len(tree.Lexed.Items) && tree.Lexed.Items[i].Start < d.Start; i++ {
			if !tree.Lexed.Items[i].Kind.IsTrivia() {
				return false
			}
		}
		words := directiveWords(tree.Lexed, d)
		switch d.Name {
		case "include":
			if len(words) != 3 || !strings.HasPrefix(words[2], "\"") || !strings.HasSuffix(words[2], "\"") {
				return false
			}
		case "pragma":
			// Include files must not change the mode of their includer.
			if !root || len(words) != 4 || words[2] != "semicolon" || words[3] != "0" && words[3] != "1" {
				return false
			}
		default:
			return false
		}
		for ; i < len(tree.Lexed.Items) && tree.Lexed.Items[i].Start < d.End; i++ {
		}
	}
	return true
}
