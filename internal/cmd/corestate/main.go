// Command corestate moves translated Pawn globals into an invocation object.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

type change struct {
	first, last int
	text        string
}

type global struct {
	declaration *ast.GenDecl
	spec        *ast.ValueSpec
}

// Pawn names its mutable lookahead variables with a leading underscore.
// Do not confuse these five C globals with ccgo's shared helper tables.
var lexerScratchGlobals = [...]string{"_pushed", "_lextok", "_lexval", "_lexstr", "_lexnewline"}

func lexerScratchGlobal(name string) bool {
	for _, scratch := range lexerScratchGlobals {
		if name == scratch {
			return true
		}
	}
	return false
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: corestate TRANSLATED_GO_FILE")
		os.Exit(2)
	}
	if err := convert(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func convert(path string) error {
	sourceBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	source := string(sourceBytes)
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, source, parser.ParseComments)
	if err != nil {
		return err
	}
	offset := positions.File(file.Pos()).Offset
	text := func(node ast.Node) string { return source[offset(node.Pos()):offset(node.End())] }

	// The translation uses package initialization for a few immutable dispatch
	// tables. Keep globals referenced outside compiler functions at package scope.
	shared, candidates := inspectGlobals(file)
	moved := make(map[*ast.Object]bool, len(candidates))
	movedLexerScratch := make(map[string]bool, len(lexerScratchGlobals))
	var fields, defaults strings.Builder
	var changes []change
	for _, candidate := range candidates {
		spec := candidate.spec
		name := spec.Names[0]
		if shared[name.Obj] {
			continue
		}
		typeText, err := variableType(spec, text)
		if err != nil {
			return err
		}
		fmt.Fprintf(&fields, "\t%s %s\n", name.Name, typeText)
		if len(spec.Values) != 0 {
			fmt.Fprintf(&defaults, "\t\t%s: %s,\n", name.Name, text(spec.Values[0]))
		}
		moved[name.Obj] = true
		if lexerScratchGlobal(name.Name) {
			movedLexerScratch[name.Name] = true
		}
		changes = append(changes, change{offset(candidate.declaration.Pos()), offset(candidate.declaration.End()), ""})
	}

	for _, scratch := range lexerScratchGlobals {
		if !movedLexerScratch[scratch] {
			return fmt.Errorf("lexer scratch global %s must have one invocation-owned declaration and no shared users", scratch)
		}
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !compilerFunction(fn) {
			continue
		}
		ast.Inspect(fn, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.Ident:
				if moved[n.Obj] {
					pos := offset(n.Pos())
					changes = append(changes, change{pos, pos, "tls.state."})
				}
			case *ast.StarExpr:
				if fromLibc(n.X, "TLS") {
					changes = append(changes, change{offset(n.X.Pos()), offset(n.X.End()), "compilerContext"})
				}
			case *ast.CallExpr:
				if len(n.Args) != 0 && fromLibc(n.Fun, "") {
					if first, ok := n.Args[0].(*ast.Ident); ok && first.Name == "tls" {
						pos := offset(first.End())
						changes = append(changes, change{pos, pos, ".TLS"})
					}
				}
			}
			return true
		})
	}

	sort.Slice(changes, func(i, j int) bool { return changes[i].first < changes[j].first })
	var output strings.Builder
	start := 0
	for _, edit := range changes {
		if edit.first < start {
			return fmt.Errorf("overlapping edits at source offset %d", edit.first)
		}
		output.WriteString(source[start:edit.first])
		output.WriteString(edit.text)
		start = edit.last
	}
	output.WriteString(source[start:])
	fmt.Fprintf(&output, "\ntype coreState struct {\n%s}\n", fields.String())
	fmt.Fprintf(&output, "\nfunc initialCoreState() coreState {\n\treturn coreState{\n%s\t}\n}\n", defaults.String())
	return os.WriteFile(path, []byte(output.String()), 0o644)
}

func inspectGlobals(file *ast.File) (map[*ast.Object]bool, []global) {
	shared := make(map[*ast.Object]bool)
	record := func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && id.Obj != nil {
			shared[id.Obj] = true
		}
		return true
	}
	var candidates []global
	for _, declaration := range file.Decls {
		switch decl := declaration.(type) {
		case *ast.FuncDecl:
			if !compilerFunction(decl) {
				ast.Inspect(decl.Body, record)
			}
		case *ast.GenDecl:
			if decl.Tok != token.VAR {
				continue
			}
			for _, spec := range decl.Specs {
				value := spec.(*ast.ValueSpec)
				for _, expr := range value.Values {
					ast.Inspect(expr, record)
				}
				if len(decl.Specs) != 1 || len(value.Names) != 1 {
					continue
				}
				if name := value.Names[0].Name; !strings.HasPrefix(name, "_") || lexerScratchGlobal(name) {
					candidates = append(candidates, global{decl, value})
				}
			}
		}
	}
	return shared, candidates
}

func compilerFunction(fn *ast.FuncDecl) bool {
	if len(fn.Type.Params.List) == 0 {
		return false
	}
	first := fn.Type.Params.List[0]
	pointer, ok := first.Type.(*ast.StarExpr)
	return ok && len(first.Names) == 1 && first.Names[0].Name == "tls" && fromLibc(pointer.X, "TLS")
}

func fromLibc(expr ast.Expr, name string) bool {
	if selector, ok := expr.(*ast.SelectorExpr); ok {
		pkg, ok := selector.X.(*ast.Ident)
		return ok && pkg.Name == "libc" && (name == "" || selector.Sel.Name == name)
	}
	return false
}

func variableType(spec *ast.ValueSpec, text func(ast.Node) string) (string, error) {
	if spec.Type != nil {
		return text(spec.Type), nil
	}
	value := spec.Values[0]
	if unary, ok := value.(*ast.UnaryExpr); ok {
		value = unary.X
	}
	switch expr := value.(type) {
	case *ast.CompositeLit:
		return text(expr.Type), nil
	case *ast.CallExpr:
		if fromLibc(expr.Fun, "UintptrFromInt32") {
			return "uintptr", nil
		}
		if name, ok := expr.Fun.(*ast.Ident); ok {
			switch name.Name {
			case "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "uintptr":
				return name.Name, nil
			}
		}
	}
	return "", fmt.Errorf("cannot infer generated state field %s from %s", spec.Names[0], text(spec.Values[0]))
}
