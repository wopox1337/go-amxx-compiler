package pawnlint

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/amxxapi"
	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Only consulted after the bytes of every potentially reachable header have
// matched the stock hash allowlist. Seed the canonical include guards only;
// other conditions are resolved by the analyzer or make the rule abstain.
var stockGuard = regexp.MustCompile(`(?m)^#if defined (\w+)\s*#endinput\s*#endif\s*#define (\w+)\b`)

func stockBindingsEligible(tree *syntax.Tree, sdk *StockIncludes) bool {
	if sdk == nil || !sdk.NoExternalSymbols || sdk.ReadResolved == nil ||
		len(tree.Lexed.Source) > 32<<10 || len(tree.Diagnostics) != 0 || !strings.HasSuffix(tree.Lexed.Name, ".sma") {
		return false
	}
	for _, d := range tree.Lexed.Diagnostics {
		// The separate stock proof checks every include and precludes
		// ctrlchar changes. Other lexer complaints are not recoverable.
		if d.Code != syntax.UncertainEscape {
			return false
		}
	}
	return true
}

func stockLintFacts(tree *syntax.Tree, opts syntax.ParseOptions, sdk *StockIncludes, bindings bool) (bool, *pawn.Analysis) {
	if !bindings {
		return verifiedStockFlow(tree, opts, sdk), nil
	}
	read := sdk.ReadResolved
	headers := map[string][]byte{}
	proof := *sdk
	proof.ReadResolved = func(name string) ([]byte, bool) {
		data, ok := read(name)
		if ok && len(data) <= 512<<10 {
			// Bind symbols from the same immutable bytes we hash, even
			// when a resolver uses a reusable read buffer.
			data = slices.Clone(data)
			headers[name] = data
		}
		return data, ok
	}
	if !verifiedStockFlow(tree, opts, &proof) {
		return false, nil
	}
	return true, analyzeVerifiedBindings(tree, opts, headers, sdk.NoLocalShadows)
}

func analyzeVerifiedBindings(tree *syntax.Tree, opts syntax.ParseOptions, headers map[string][]byte, local bool) *pawn.Analysis {
	return analyzeVerifiedMixedBindings(tree, opts, headers, local, nil)
}

func analyzeVerifiedMixedBindings(tree *syntax.Tree, opts syntax.ParseOptions, headers map[string][]byte, local bool, project map[string]*syntax.Tree) *pawn.Analysis {
	absent := make(map[string]bool)
	for _, data := range headers {
		if match := stockGuard.FindSubmatch(data); match != nil && string(match[1]) == string(match[2]) {
			absent[string(match[1])] = true
		}
	}
	a := pawn.Analyze(pawn.Source{Name: tree.Lexed.Name, Text: string(tree.Lexed.Source)}, pawn.Options{
		InitialEscape: opts.InitialEscape, StrictSemicolons: opts.StrictSemicolons,
		MaxIncludes: 64, MaxIncludeBytes: 1 << 20, EvaluateConditions: true,
		ConditionInputs: pawn.ConditionInputs{Absent: absent},
		ResolveInclude: func(req pawn.IncludeRequest) (pawn.Source, bool) {
			if dep := project[req.Path]; dep != nil && req.Quoted && req.From == tree.Lexed.Name && !req.Optional {
				return pawn.Source{Name: req.Path, Text: string(dep.Lexed.Source)}, true
			}
			if req.LocalSearch && !local || req.Optional {
				return pawn.Source{}, false
			}
			name := req.Path
			if !strings.HasSuffix(name, ".inc") {
				name += ".inc"
			}
			data, ok := headers[name]
			return pawn.Source{Name: name, Text: string(data)}, ok
		},
	})
	for _, inc := range a.Includes {
		if inc.Status != pawn.IncludeLoaded && inc.Status != pawn.IncludeInactive {
			return nil
		}
	}
	return a
}

func checkDeprecatedNative(c *Context) {
	if c.language == nil || c.language.stockSymbols == nil {
		return
	}
	a := c.language.stockSymbols
	items := c.Tree.Lexed.Items
	deprecations := map[pawn.SymbolID]amxxapi.Deprecation{}
	checked := map[pawn.SymbolID]bool{}
	for _, r := range a.References {
		if r.Location.File != 1 || r.Namespace != pawn.ValueName || r.Guard != 0 ||
			r.Status != pawn.Resolved || len(r.Candidates) != 1 ||
			r.MacroStatus != pawn.Unresolved || len(r.MacroCandidates) != 0 {
			continue
		}
		id := r.Candidates[0]
		s, _ := a.Declaration(id)
		if s.Kind != pawn.Native || s.Location.File == 1 || s.Guard != 0 {
			continue
		}
		span := syntax.Span(r.Location.Span)
		if !c.Definite(span) || !followedByOpenParen(c, items, span.End) {
			continue
		}
		if !checked[id] {
			checked[id] = true
			if d, ok := amxxapi.NativeDeprecation(a, id); ok {
				deprecations[id] = d
			}
		}
		if d, ok := deprecations[id]; ok {
			message := fmt.Sprintf("Native %q is deprecated in %s", r.Name, a.Files[s.Location.File-1].Source.Name)
			if detail := strings.Join(strings.Fields(d.Message), " "); detail != "" {
				message += ": " + detail
			}
			c.Emit(span, message)
		}
	}
}

func followedByOpenParen(c *Context, items []syntax.Item, end int) bool {
	i := sort.Search(len(items), func(i int) bool { return items[i].Start >= end })
	for ; i < len(items); i++ {
		t := items[i]
		if !t.Kind.IsTrivia() {
			return c.sourceWord(t) == "(" && c.Definite(t.Span)
		}
	}
	return false
}
