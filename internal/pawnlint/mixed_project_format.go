package pawnlint

import (
	"bytes"
	"io/fs"
	"path"
	"regexp"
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

// The pinned compiler installs only __DATE__, __TIME__, __FILE__, and
// __BINARY__ as built-in substitutes; its predefined constants also fall
// outside this private name shape. Opt in only to an empty, one-shot guard
// on a declaration-only header. Do not model arbitrary conditional code.
var projectFormatGuard = regexp.MustCompile(`^(?:[ \t]*(?://[^\\\r\n\x00]*)?\r?\n)*([ \t]*#if[ \t]+defined[ \t]+(_[A-Za-z0-9_]{1,39}_included)[ \t]*\r?\n[ \t]*#endinput[ \t]*\r?\n[ \t]*#endif[ \t]*\r?\n[ \t]*#define[ \t]+(_[A-Za-z0-9_]{1,39}_included)[ \t]*\r?\n)`)

// Derive the single reachable declaration view while preserving byte spans.
// The caller must still exclude all other occurrences of the guard name
// throughout the proven closure before trusting this derived view.
func mixedFormatProjectSource(text []byte, dep *syntax.Tree) ([]byte, string, bool) {
	if len(dep.Lexed.Directives) == 0 {
		return text, "", true
	}
	match := projectFormatGuard.FindSubmatchIndex(text)
	if len(dep.Lexed.Directives) != 4 || len(match) != 8 ||
		!bytes.Equal(text[match[4]:match[5]], text[match[6]:match[7]]) ||
		dep.Lexed.Directives[3].End != match[1] {
		return nil, "", false
	}
	for i, d := range dep.Lexed.Directives {
		if d.Continued || d.Name != [...]string{"if", "endinput", "endif", "define"}[i] {
			return nil, "", false
		}
	}
	guard := string(text[match[4]:match[5]])
	view := slices.Clone(text)
	for i := match[2]; i < match[3]; i++ {
		if view[i] != '\r' && view[i] != '\n' {
			view[i] = ' '
		}
	}
	return view, guard, true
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
	guards := make(map[string]bool)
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
		view, guard, ok := mixedFormatProjectSource(text, &dep)
		if !ok || guards[guard] {
			return nil
		}
		if guard != "" {
			guards[guard] = true
			dep = syntax.Parse(name, view, opts)
		}
		if !projectFormatPreamble(&dep, false) {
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
	}, stock1105490, sdk.NoLocalShadows, project, sdk.NoExternalSymbols) {
		return nil
	}
	// All compiler input capable of defining or observing these names
	// has now been determined. Raw occurrence checks deliberately also
	// reject comments/strings: it is safer than treating an occurrence
	// in preprocessor patterns or replacements as harmless.
	for guard := range guards {
		key := []byte(guard)
		if bytes.Contains(root.Lexed.Source, key) {
			return nil
		}
		for _, dep := range project {
			if bytes.Contains(dep.Lexed.Source, key) {
				return nil
			}
		}
		for _, header := range headers {
			if bytes.Contains(header, key) {
				return nil
			}
		}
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
