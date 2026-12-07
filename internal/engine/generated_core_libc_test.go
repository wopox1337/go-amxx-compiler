package engine

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// This inventory guards the direct libc boundary of all translated cores.
// Being listed is not a concurrency guarantee. Wrappers, aliases, and the
// implementations behind these selectors still need their own audit.
func TestGeneratedCoreLibcInventory(t *testing.T) {
	names, err := filepath.Glob("core_*_*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no translated cores found")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkCoreLibc(src); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func checkCoreLibc(src []byte) error {
	classified := map[string]string{}
	for category, names := range map[string]string{
		"allocation": "Xcalloc Xfree Xmalloc Xrealloc",
		"memory and strings": `
			Xmemcpy Xmemmove Xmemset Xstrcasecmp X_stricmp Xstrcat Xstrchr Xstrcmp
			Xstrcpy Xstrlen Xstrncat Xstrncmp Xstrncpy Xstrrchr
			X__builtin___memcpy_chk X__builtin___memmove_chk X__builtin___memset_chk
			X__builtin___strcat_chk X__builtin___strcpy_chk X__builtin___strncat_chk X__builtin___strncpy_chk`,
		"formatting and conversion": `
			Xatoi Xstrtol Xpow Xsprintf X_snprintf X__builtin_snprintf
			X__builtin___snprintf_chk X__builtin___sprintf_chk Xsscanf`,
		"character classification and locale": `
			Xisalpha Xisdigit Xisspace Xisupper Xtolower X__tolower X__maskrune X_DefaultRuneLocale`,
		"host access": "Xaccess",
		"assertion":   "X__assert_fail X__assert_rtn",
	} {
		for _, name := range strings.Fields(names) {
			if old, ok := classified[name]; ok {
				return fmt.Errorf("duplicate classification for %s: %s and %s", name, old, category)
			}
			classified[name] = category
		}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "core.go", src, 0)
	if err != nil {
		return err
	}
	runtimeNames := map[string]bool{}
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		var name string
		switch path {
		case "modernc.org/libc":
			name = "libc"
		case "github.com/wopox1337/go-amxx-compiler/internal/ccruntime":
			name = "ccruntime"
		default:
			continue
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == "." || name == "_" {
			return fmt.Errorf("cannot audit C-runtime import %s as %s", path, name)
		}
		runtimeNames[name] = true
	}
	if len(runtimeNames) == 0 {
		return fmt.Errorf("no recognized C-runtime import to audit")
	}

	var unclassified error
	ast.Inspect(f, func(n ast.Node) bool {
		if unclassified != nil {
			return false
		}
		s, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := s.X.(*ast.Ident)
		if !ok || !runtimeNames[id.Name] || id.Obj != nil || !strings.HasPrefix(s.Sel.Name, "X") {
			return true
		}
		if _, ok := classified[s.Sel.Name]; !ok {
			unclassified = fmt.Errorf("%s: unclassified direct libc selector %s", fset.Position(s.Pos()), s.Sel.Name)
		}
		return true
	})
	return unclassified
}

func TestCoreLibcInventoryRejectsUnauditedSelectors(t *testing.T) {
	const prefix = "package engine\nimport libc \"modernc.org/libc\"\n"
	for _, tt := range []struct {
		snippet string
		want    string
	}{
		{"func uses() { libc.Xsetlocale(nil, 0, 0) }", "Xsetlocale"},
		{"var uses = libc.Xstdout", "Xstdout"},
		{"func uses() { _ = libc.X_DefaultRuneLocale; _ = libc.Xmalloc }", ""},
		{"func uses(libc struct{ Xunknown int }) { _ = libc.Xunknown }", ""},
	} {
		t.Run(tt.snippet, func(t *testing.T) {
			err := checkCoreLibc([]byte(prefix + tt.snippet))
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "unclassified direct libc selector "+tt.want) {
				t.Fatalf("want unclassified %s, got %v", tt.want, err)
			}
		})
	}
}

func TestCoreLibcInventoryFollowsImportAlias(t *testing.T) {
	const source = `package engine
import runtimeABI "github.com/wopox1337/go-amxx-compiler/internal/ccruntime"
var uses = runtimeABI.Xstdout
`
	if err := checkCoreLibc([]byte(source)); err == nil || !strings.Contains(err.Error(), "unclassified direct libc selector Xstdout") {
		t.Fatalf("want unclassified alias selector, got %v", err)
	}
}
