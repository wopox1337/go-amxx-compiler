package pawnlint

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
	"github.com/wopox1337/go-amxx-compiler/pawn"
)

// Exact quoted paths only. Keep the path subset portable.
func quotedMixedFormatPath(words []string) string {
	if len(words) != 3 || len(words[2]) < 3 || words[2][0] != '"' || words[2][len(words[2])-1] != '"' {
		return ""
	}
	name := words[2][1 : len(words[2])-1]
	if !fs.ValidPath(name) || !strings.HasSuffix(name, ".inc") {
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
		name := quotedMixedFormatPath(directiveWords(root.Lexed, d))
		if name == "" {
			continue // The ordinary stock proof verifies this directive.
		}
		key := strings.ToLower(name)
		text, ok := files[name]
		if !ok && len(folded[key]) == 0 {
			continue // A quoted SDK header is still eligible for stock proof.
		}
		if !ok || mixedSDKPath(key) || project[name] != nil || len(folded[key]) != 1 ||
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
			if child.Kind == syntax.FunctionNode && plainNativeDeclaration(&ctx, child) {
				declarations++
			} else if child.Kind != syntax.TokenNode || len(ctx.significant(child)) != 0 {
				return nil
			}
		}
		if declarations == 0 {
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
	bound := 0
	for i, file := range model.Files {
		if contracts, ok := known[file.Source.Name]; ok {
			bound++
			if len(contracts) != 0 {
				resolved[pawn.FileID(i+1)] = contracts
			}
		}
	}
	if bound != len(project) {
		return nil
	}
	return &projectFormatFacts{model: model, contracts: resolved, verifiedStock: true}
}

// The stock and project files must have distinct identities even on hosts
// with case-insensitive lookup. A qualified name never matches a stock key.
func mixedSDKPath(name string) bool {
	if strings.Contains(name, "/") {
		return false
	}
	if name == "default.inc" {
		return true
	}
	for stockName := range stock1105490 {
		if strings.EqualFold(name, stockName) {
			return true
		}
	}
	for stockName := range compatiblePackageHeaders {
		if strings.EqualFold(name, stockName) {
			return true
		}
	}
	return false
}

func plainNativeDeclaration(c *Context, decl *syntax.Node) bool {
	if !c.Definite(decl.Span) {
		return false
	}
	tokens := c.significant(decl)
	if len(tokens) < 3 || c.sourceWord(tokens[0]) != "native" || c.sourceWord(tokens[len(tokens)-1]) != ";" {
		return false
	}
	var params *syntax.Node
	for _, child := range decl.Children {
		switch child.Kind {
		case syntax.ParametersNode:
			params = child
		case syntax.TokenNode:
		default:
			return false
		}
	}
	if params == nil {
		return false
	}
	// A native alias isn't a declaration with the same callable
	// identity. Decline instead of proving compatibility.
	for _, t := range tokens {
		if t.Start >= params.End && c.sourceWord(t) != ";" {
			return false
		}
	}
	return true
}
