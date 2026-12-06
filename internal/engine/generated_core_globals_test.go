package engine

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// This is a conservative inventory, not an unsafe-pointer alias analysis or
// evidence that native libc and concurrent invocations are safe. In particular
// it does not trace the bytes behind ccgo's C string pool or assertion names.
func TestGeneratedCoreGlobalInventory(t *testing.T) {
	names, err := filepath.Glob("core_*_*.go")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"core_darwin_amd64.go", "core_darwin_arm64.go", "core_linux_amd64.go", "core_linux_arm64.go", "core_wasip1_wasm.go", "core_windows_amd64.go"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("audit generated core variants: got %v, want %v", names, want)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkCoreGlobals(src); err != nil {
				t.Fatal(err)
			}
		})
	}
}

var (
	ccgoFunctionName = regexp.MustCompile(`^__func__[0-9]*$`)
	relocation       = regexp.MustCompile(`^\*\(\*uintptr\)\(unsafe.Add\(p, [0-9]+\)\) = __ccgo_fp\([a-zA-Z0-9_]+\)$`)
)

func checkCoreGlobals(src []byte) error {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "core.go", src, 0)
	if err != nil {
		return err
	}
	tables := map[string]bool{"op1": false, "unopers": false, "opcodelist": false, "sequences_cmp": false}
	roots := map[*ast.Object]string{}
	declarations := map[*ast.Ident]bool{}
	for _, d := range f.Decls {
		decl, ok := d.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, s := range decl.Specs {
			for _, id := range s.(*ast.ValueSpec).Names {
				declarations[id] = true
				if _, ok := tables[id.Name]; ok {
					tables[id.Name] = true
					roots[id.Obj] = id.Name
					continue
				}
				if id.Name != "_" && id.Name != "__ccgo_ts" && id.Name != "__ccgo_ts1" && !ccgoFunctionName.MatchString(id.Name) {
					return fmt.Errorf("%s: unclassified package variable %s", fs.Position(id.Pos()), id.Name)
				}
			}
		}
	}

	parents := map[ast.Node]ast.Node{}
	var stack, nodes []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		nodes = append(nodes, n)
		return true
	})
	formatted := func(n ast.Node) string {
		var out bytes.Buffer
		if n != nil {
			_ = printer.Fprint(&out, token.NewFileSet(), n)
		}
		return out.String()
	}
	relocationCounts := map[string]int{}
	aliasCount := 0
	for _, n := range nodes {
		var name string
		switch x := n.(type) {
		case *ast.Ident:
			name = roots[x.Obj]
			if declarations[x] || name == "" {
				continue
			}
			parent := parents[x]
			if name == "sequences_cmp" {
				call, ok := parents[parents[parent]].(*ast.CallExpr)
				if ok {
					kv, ok := parents[call].(*ast.KeyValueExpr)
					if ok && kv.Value == call && formatted(kv) == "sequences: uintptr(unsafe.Pointer(&sequences_cmp))" {
						lit, ok := parents[kv].(*ast.CompositeLit)
						if ok && formatted(lit.Type) == "coreState" && inCoreFunction(parents, lit, "initialCoreState") {
							aliasCount++
							continue
						}
					}
				}
			} else if idx, ok := parent.(*ast.IndexExpr); ok && idx.X == x {
				if name != "opcodelist" && coreTableScalarRead(parents, idx) {
					continue
				}
				if sel, ok := parents[idx].(*ast.SelectorExpr); ok && sel.X == idx && name == "opcodelist" {
					switch sel.Sel.Name {
					case "Fname":
						if coreStringRead(parents, sel, formatted, "libc.Xstrcasecmp", 1, 2) || coreStringRead(parents, sel, formatted, "libc.X_stricmp", 1, 2) {
							continue
						}
					case "Ffunc1", "Fsegment", "Fopcode":
						if coreTableScalarRead(parents, sel) {
							continue
						}
					}
				}
			} else if coreInitRelocation(parents, x, name, formatted) {
				relocationCounts[name]++
				continue
			}
		case *ast.SelectorExpr:
			if x.Sel.Name != "sequences" {
				continue
			}
			name = "tls.state.sequences"
			if formatted(x.X) == "tls.state" && inCoreFunction(parents, x, "stgopt") {
				if b, ok := parents[x].(*ast.BinaryExpr); ok {
					switch b.Op {
					case token.NEQ:
						if b.X == x && formatted(b.Y) == "libc.UintptrFromInt32(0)" {
							continue
						}
					case token.ADD:
						if b.X == x && strings.ReplaceAll(formatted(b.Y), " ", "") == "uintptr(seq)*24" {
							// The three conversion nodes and parens are ccgo's raw pointer load.
							// Accept only the complete known expression, not a prefix or escape.
							outer := parents[parents[parents[parents[b]]]]
							if sel, ok := parents[outer].(*ast.SelectorExpr); ok &&
								strings.ReplaceAll(formatted(sel.X), " ", "") == "(*(*SEQUENCE)(__ccgo_ptr(tls.state.sequences+uintptr(seq)*24)))" {
								switch sel.Sel.Name {
								case "Fsavesize":
									if coreTableScalarRead(parents, sel) {
										continue
									}
								case "Ffind":
									if coreStringRead(parents, sel, formatted, "matchsequence", 3) {
										continue
									}
								case "Freplace":
									if coreStringRead(parents, sel, formatted, "replacesequence", 1) {
										continue
									}
								}
							}
						}
					}
				}
			}
		default:
			continue
		}
		return fmt.Errorf("%s: unapproved use of %s", fs.Position(n.Pos()), name)
	}
	for _, name := range []string{"op1", "unopers", "opcodelist", "sequences_cmp"} {
		if !tables[name] {
			return fmt.Errorf("missing package table %s", name)
		}
		if name != "sequences_cmp" && relocationCounts[name] != 1 {
			return fmt.Errorf("%s: expected one initialization-only relocation", name)
		}
	}
	if aliasCount != 1 {
		return fmt.Errorf("expected one sequence table alias, got %d", aliasCount)
	}
	return nil
}

func inCoreFunction(parents map[ast.Node]ast.Node, n ast.Node, name string) bool {
	for ; n != nil; n = parents[n] {
		if fn, ok := n.(*ast.FuncDecl); ok {
			return fn.Name.Name == name
		}
	}
	return false
}

// A scalar dereference may be copied, but extracting its address, re-indexing,
// taking a slice, or using it as an assignment/increment target is not a read.
func coreTableScalarRead(parents map[ast.Node]ast.Node, n ast.Node) bool {
	for {
		switch p := parents[n].(type) {
		case *ast.ParenExpr:
			n = p
			continue
		case *ast.AssignStmt:
			for _, rhs := range p.Rhs {
				if rhs == n {
					return true
				}
			}
			return false
		case *ast.UnaryExpr:
			return p.Op != token.AND
		case *ast.BinaryExpr, *ast.CallExpr, *ast.CompositeLit:
			return true
		default:
			return false
		}
	}
}

func coreStringRead(parents map[ast.Node]ast.Node, n ast.Node, formatted func(ast.Node) string, reader string, args ...int) bool {
	switch p := parents[n].(type) {
	case *ast.BinaryExpr:
		return p.X == n && (p.Op == token.EQL || p.Op == token.NEQ) && formatted(p.Y) == "libc.UintptrFromInt32(0)"
	case *ast.CallExpr:
		if formatted(p.Fun) == reader {
			for _, i := range args {
				if i < len(p.Args) && p.Args[i] == n {
					return true
				}
			}
		}
	}
	return false
}

func coreInitRelocation(parents map[ast.Node]ast.Node, id *ast.Ident, name string, formatted func(ast.Node) string) bool {
	address := parents[id]
	call := parents[address]
	first, ok := parents[call].(*ast.AssignStmt)
	if !ok || formatted(first) != "p := unsafe.Pointer(&"+name+")" {
		return false
	}
	body, ok := parents[first].(*ast.BlockStmt)
	if !ok || len(body.List) < 2 || body.List[0] != first {
		return false
	}
	fn, ok := parents[body].(*ast.FuncDecl)
	if !ok || fn.Name.Name != "init" {
		return false
	}
	for _, stmt := range body.List[1:] {
		if !relocation.MatchString(formatted(stmt)) {
			return false
		}
	}
	return true
}

func TestCoreGlobalInventoryRejectsNewStateUses(t *testing.T) {
	src, err := os.ReadFile("core_linux_amd64.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, snippet, want string }{
		{"new-global", "var scratch int", "unclassified package variable scratch"},
		{"array-write", "func unwanted() { op1[0] = 0 }", "unapproved use of op1"},
		{"array-address", "func unwanted() { _ = &unopers[0] }", "unapproved use of unopers"},
		{"string-escape", "func unwanted() { _ = opcodelist[0].Fname }", "unapproved use of opcodelist"},
		{"sequence-address", "func unwanted() { _ = &sequences_cmp }", "unapproved use of sequences_cmp"},
		{"init-alias-escape", "func init() { p := unsafe.Pointer(&op1); sink(p) }", "unapproved use of op1"},
		{"sequence-alias", "func unwanted(tls *compilerContext) { _ = tls.state.sequences }", "unapproved use of tls.state.sequences"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkCoreGlobals(append(append([]byte(nil), src...), "\n"+tc.snippet+"\n"...))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestCoreGlobalInventoryRejectsSequenceWrite(t *testing.T) {
	src, err := os.ReadFile("core_linux_amd64.go")
	if err != nil {
		t.Fatal(err)
	}
	next := bytes.Replace(src, []byte("debut = start\n"), []byte("debut = start\n (*(*SEQUENCE)(__ccgo_ptr(tls.state.sequences + uintptr(seq)*24))).Ffind = 0\n"), 1)
	if bytes.Equal(next, src) {
		t.Fatal("missing optimizer fixture insertion point")
	}
	if err := checkCoreGlobals(next); err == nil || !strings.Contains(err.Error(), "unapproved use of tls.state.sequences") {
		t.Fatalf("sequence table write was not identified: %v", err)
	}
}
