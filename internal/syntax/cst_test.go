package syntax

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkTree(t testing.TB, src []byte, tree Tree) map[NodeKind]int {
	t.Helper()
	counts := make(map[NodeKind]int)
	var out []byte
	next := 0
	var walk func(*Node)
	walk = func(n *Node) {
		counts[n.Kind]++
		if n.Start < 0 || n.Start > n.End || n.End > len(src) {
			t.Fatalf("invalid %s span %+v", n.Kind, n.Span)
		}
		if n.Kind == TokenNode {
			if n.Token != next || n.Token >= len(tree.Lexed.Items) || n.Span != tree.Lexed.Items[n.Token].Span || len(n.Children) != 0 {
				t.Fatalf("leaf %d: %+v", next, n)
			}
			next++
			out = append(out, src[n.Start:n.End]...)
			return
		}
		if n.Token != -1 {
			t.Fatalf("composite has raw token %d", n.Token)
		}
		cursor := n.Start
		for _, child := range n.Children {
			if child.Start != cursor || child.End > n.End {
				t.Fatalf("%s %+v at %d: invalid child %s %+v (source %q)", n.Kind, n.Span, cursor, child.Kind, child.Span, src)
			}
			walk(child)
			cursor = child.End
		}
		if cursor != n.End {
			t.Fatalf("%s unexplained bytes %d..%d", n.Kind, cursor, n.End)
		}
	}
	if tree.Root.Span != (Span{0, len(src)}) {
		t.Fatalf("root span %+v", tree.Root.Span)
	}
	walk(tree.Root)
	if next != len(tree.Lexed.Items) || !bytes.Equal(out, src) {
		t.Fatalf("CST differs at %d raw items: %q, want %q", next, out, src)
	}
	for _, d := range tree.Diagnostics {
		if d.Start < 0 || d.Start > d.End || d.End > len(src) {
			t.Fatalf("bad diagnostic span %+v", d)
		}
	}
	return counts
}

func TestCSTPawnExpressionShapes(t *testing.T) {
	src := []byte(`stock count(const {Float,_}:values[], index = 0)
	return format(.message = "hello" + " world", .value = 0 <= index < 32)
new matrix[3 char]
`)
	tree := Parse("expressions.sma", src, ParseOptions{})
	c := checkTree(t, src, tree)
	if len(tree.Diagnostics) != 0 || c[NamedArgumentNode] != 2 || c[ComparisonNode] != 1 ||
		c[StringConcatNode] != 1 || c[UnaryNode] != 1 || c[FunctionNode] != 1 {
		t.Fatalf("unexpected expression shape: counts=%v diagnostics=%v", c, tree.Diagnostics)
	}
}

func TestCSTRawRanges(t *testing.T) {
	data, err := os.ReadFile("../compat/testdata/dialect/raw-ranges.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		SourceHex string
		EOF       [2]int
	}
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	src, err := hex.DecodeString(golden.SourceHex)
	if err != nil {
		t.Fatal(err)
	}
	tree := Parse("raw.sma", src, ParseOptions{})
	checkTree(t, src, tree)
	item := tree.Lexed.Items[len(tree.Lexed.Items)-1]
	if item.Span != (Span{golden.EOF[0], golden.EOF[1]}) {
		t.Fatalf("EOF: %+v", item)
	}
}

func TestCSTDeclarationsExpressionsStatements(t *testing.T) {
	src := []byte("#pragma semicolon 1\r\n" +
		"native Float:calc(const Float:values[], index = 0);\r\n" +
		"enum Slot (+= 2) { Slot_A, Slot_B = 3 };\r\n" +
		"public @run(id) {\n" +
		"new Float:values[2] = {1.0, 2.0};\n" +
		"for (new i = 0; i < 2; ++i) values[i] += calc(values, i) * 2.0;\n" +
		"if (id) return id ? 1 : 2; else return 0;\n" +
		"switch (id) { case 1..3, 5: return 1; default: return 0; }\n" +
		"}")
	tree := Parse("normal.sma", src, ParseOptions{})
	if len(tree.Diagnostics) != 0 {
		t.Fatalf("diagnostics: %+v", tree.Diagnostics)
	}
	counts := checkTree(t, src, tree)
	for k, want := range map[NodeKind]int{FunctionNode: 2, EnumNode: 1, EnumMemberNode: 2, VariableNode: 2, CallNode: 1, LoopNode: 1, IfNode: 1, TernaryNode: 1, SwitchNode: 1, CaseNode: 2, DirectiveNode: 1} {
		if counts[k] != want {
			t.Errorf("%s count=%d, want %d", k, counts[k], want)
		}
	}
}

func TestCSTDirectivesAndMode(t *testing.T) {
	src := []byte("\xef\xbb\xbf#define M(%1) %1 + \\\r\n\t2\r\n" +
		"#if 0\r\npublic good() { return M(1); }\r\n#else\r\n" +
		"#if defined ANY\r\nnew x\r\n#endif\r\n#endif\r\n" +
		"#pragma semicolon 1\r\nnew strict\r\n" +
		"#include <unknown>\r\nnew uncertain\r\n" +
		"#pragma semicolon 0\r\nnew permissive\r\n// raw \xff")
	tree := Parse("branches.sma", src, ParseOptions{})
	counts := checkTree(t, src, tree)
	if counts[ConditionalNode] != 2 || counts[BranchNode] != 3 || counts[ImplicitEndNode] != 3 {
		t.Fatalf("branch or mode structure wrong: %+v", counts)
	}
	if len(tree.Diagnostics) != 1 || tree.Diagnostics[0].Message != "expected ;" {
		t.Fatalf("strict diagnostics: %+v", tree.Diagnostics)
	}
}

func TestCSTDialectAndRecovery(t *testing.T) {
	entries, err := os.ReadDir("../compat/testdata/dialect")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".sma" && filepath.Ext(e.Name()) != ".inc" {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("../compat/testdata/dialect", e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			checkTree(t, src, Parse(e.Name(), src, ParseOptions{}))
		})
	}
	for _, s := range []string{
		"public broken(id, {\nnew a[ = 1;\n}\npublic recovered() {}",
		"#if one\npublic broken() {\n#else\npublic recovered() {}\n",
		"new x = " + strings.Repeat("(", 1000) + "1" + strings.Repeat(")", 1000) + "\nnew y = 2;",
		"new x = " + strings.Repeat("a+", 1000) + "1\nnew y = 2;",
		"new x = 1 +\n 2\nnew missing = \n public recovered() {}",
		"public f() { for (; x; y ) { a(b,c[1]); }",
	} {
		tree := Parse("broken.sma", []byte(s), ParseOptions{})
		counts := checkTree(t, []byte(s), tree)
		if counts[MissingNode]+counts[ErrorNode] == 0 {
			t.Fatalf("no recovery on %.120q", s)
		}
	}
}

func FuzzCSTLossless(f *testing.F) {
	for _, seed := range []string{"", "aπ\r\nZ", "new x = ;", "public f(] { if (x + ) return; }", "#if X\n#else\n\xff\n#endif", "new x = (1 + 2) * 3;"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > 16<<10 {
			t.Skip()
		}
		checkTree(t, src, Parse("editor.sma", src, ParseOptions{}))
	})
}

// Opt-in broader smoke test with the upstream Pawn source tree pinned by the
// dialect contract. Recovery diagnostics here characterize source coverage;
// preprocessing may make an otherwise recovered file valid.
func TestCSTUpstreamSDK(t *testing.T) {
	root := os.Getenv("AMXX_CST_SDK")
	if root == "" {
		t.Skip("set AMXX_CST_SDK to an AMXX checkout")
	}
	scripts, includes, recovered := 0, 0, 0
	err := filepath.WalkDir(filepath.Join(root, "plugins"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch filepath.Ext(path) {
		case ".sma":
			scripts++
		case ".inc":
			includes++
		default:
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tree := Parse(path, src, ParseOptions{})
		checkTree(t, src, tree)
		if len(tree.Diagnostics) > 0 {
			recovered++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scripts == 0 || includes == 0 {
		t.Fatal("missing upstream Pawn files")
	}
	t.Logf("%d scripts and %d includes preserved byte-for-byte; %d files had parser recovery diagnostics", scripts, includes, recovered)
}

func TestCSTConstReferenceParameter(t *testing.T) {
	s := []byte("native stock_probe(const &id, &other);\nforward state_changed(const &Float:time);\n")
	tree := Parse("stock-reference.inc", s, ParseOptions{})
	c := checkTree(t, s, tree)
	if len(tree.Diagnostics) != 0 || c[FunctionNode] != 2 || c[ParameterNode] != 3 {
		t.Fatalf("reference parameter recovery: %+v; counts: %v", tree.Diagnostics, c)
	}
	for _, src := range []string{"native bad(const &&id);\n", "native bad(const & &id);\n"} {
		b := []byte(src)
		tree := Parse("invalid.inc", b, ParseOptions{})
		checkTree(t, b, tree)
		if len(tree.Diagnostics) == 0 {
			t.Fatalf("expected diagnostics for %q", src)
		}
	}
}
