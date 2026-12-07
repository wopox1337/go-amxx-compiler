package pawnlint

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Qualified path operands cannot collide with stock names, which don't
// accept separators. Keep the initial path subset portable.
func qualifiedQuotedFormatPath(words []string) string {
	if len(words) != 3 || len(words[2]) < 3 || words[2][0] != '"' || words[2][len(words[2])-1] != '"' {
		return ""
	}
	name := words[2][1 : len(words[2])-1]
	if !fs.ValidPath(name) || !strings.Contains(name, "/") || !strings.HasSuffix(name, ".inc") {
		return ""
	}
	for i := range len(name) {
		c := name[i]
		if !macroWord(c) && c != '.' && c != '-' && c != '/' {
			return ""
		}
	}
	return name
}

func mixedProjectFormatBindings(root *syntax.Tree, opts syntax.ParseOptions, sdk *StockIncludes, files map[string][]byte, folded map[string][]string) *projectFormatFacts {
	if !stockBindingsEligible(root, sdk) || sdk.SDK != StockAMXX1105490 ||
		!sdk.NoImplicitPrefix || !sdk.NoLocalShadows ||
		opts.InitialEscape != 0 && opts.InitialEscape != '^' ||
		path.Dir(root.Lexed.Name) != "." {
		return nil
	}
	project := make(map[string]*syntax.Tree)
	known := make(map[string]map[syntax.Span]formatSlots)
	total := 0
	for _, d := range root.Lexed.Directives {
		if d.Name != "include" {
			continue
		}
		name := qualifiedQuotedFormatPath(directiveWords(root.Lexed, d))
		if name == "" {
			continue // The ordinary stock proof verifies this directive.
		}
		text, ok := files[name]
		if !ok || project[name] != nil || len(folded[strings.ToLower(name)]) != 1 ||
			len(project) >= 8 || len(text) > 64<<10 || len(text) > (128<<10)-total {
			return nil
		}
		dep := syntax.Parse(name, text, opts)
		if len(dep.Lexed.Directives) != 0 || !projectFormatPreamble(&dep, false) {
			return nil
		}
		ctx := newContextWithResolvedModes(&dep, true)
		contracts := ctx.localFormatContracts()
		declarations := 0
		for _, child := range dep.Root.Children {
			if child.Kind == syntax.FunctionNode {
				declarations++
			} else if child.Kind != syntax.TokenNode || len(ctx.significant(child)) != 0 {
				return nil
			}
		}
		if len(contracts) == 0 || len(contracts) != declarations {
			return nil
		}
		project[name] = &dep
		known[name] = contracts
		total += len(text)
	}
	if len(project) == 0 {
		return nil
	}
	headers := map[string][]byte{}
	if !proveStockFlowWithProject(root, func(name string) ([]byte, bool) {
		data, ok := sdk.ReadResolved(name)
		if ok && len(data) <= 512<<10 {
			// Bind symbols from identical bytes to the proof.
			data = slices.Clone(data)
			headers[name] = data
		}
		return data, ok
	}, stock1105490, sdk.NoLocalShadows, project) {
		return nil
	}
	model := analyzeVerifiedMixedBindings(root, opts, headers, sdk.NoLocalShadows, project)
	if model == nil {
		return nil
	}
	resolved := make(map[pawn.FileID]map[syntax.Span]formatSlots)
	for i, file := range model.Files {
		if contracts := known[file.Source.Name]; len(contracts) != 0 {
			resolved[pawn.FileID(i+1)] = contracts
		}
	}
	if len(resolved) != len(project) {
		return nil
	}
	return &projectFormatFacts{model: model, contracts: resolved, verifiedStock: true}
}
