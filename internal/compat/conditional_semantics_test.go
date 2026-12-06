package compat

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wopox1337/go-amxx-compiler/internal/semantic"
)

// Exercise the same source against the editor model and against actual AMXX
// exports. With AMXX_REFERENCE set, also compare with the pinned compiler.
func TestActiveArmCompilerParity(t *testing.T) {
	dir := t.TempDir()
	sources := make(map[string]semantic.Source)
	for _, name := range []string{"active-arms.sma", "active-config.inc"} {
		raw, err := os.ReadFile(filepath.Join("..", "semantic", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		sources[name] = semantic.Source{Name: name, Bytes: raw}
		writeFile(t, filepath.Join(dir, name), string(raw))
	}
	m := semantic.Analyze(sources["active-arms.sma"], semantic.Options{
		EvaluateConditions: true, ResolveInclude: func(req semantic.IncludeRequest) (semantic.Source, bool) {
			s, ok := sources[req.Path]
			return s, ok
		},
	})
	if len(m.Guards) != 5 || m.Guards[1].Activity != semantic.ActivityActive || m.Guards[3].Activity != semantic.ActivityActive ||
		m.Guards[0].Activity != semantic.ActivityInactive || m.Guards[2].Activity != semantic.ActivityInactive || m.Guards[4].Activity != semantic.ActivityInactive {
		t.Fatalf("incorrect source-selected arms: %+v", m.Guards)
	}
	args := []string{"active-arms.sma", "-oresult", "-d0", "-E"}
	want := []string{"compiler_selected", "main"}
	ours := runCompiler(t, buildCompiler(t), dir, args)
	checkConditionalPublics(t, ours.exit, ours.stdout, ours.files["result.amxx"], want)
	if ref := os.Getenv("AMXX_REFERENCE"); ref != "" {
		theirs := runCompiler(t, absolute(t, ref), dir, args)
		checkConditionalPublics(t, theirs.exit, theirs.stdout, theirs.files["result.amxx"], want)
		compare(t, ours, theirs)
	}
}

func checkConditionalPublics(t *testing.T, exit int, output string, plugin []byte, want []string) {
	t.Helper()
	if exit != 0 {
		t.Fatalf("compiler exit %d: %s", exit, output)
	}
	_, image := decodePlugin(t, plugin)
	if len(image) < 56 || binary.LittleEndian.Uint16(image[4:]) != 0xf1e0 {
		t.Fatal("invalid AMX image header")
	}
	first := int(binary.LittleEndian.Uint32(image[32:36]))
	end := int(binary.LittleEndian.Uint32(image[36:40]))
	width := int(binary.LittleEndian.Uint16(image[10:12]))
	if first < 56 || end < first || end > len(image) || width != 8 || (end-first)%width != 0 {
		t.Fatalf("invalid public table: range %d..%d, width %d", first, end, width)
	}
	var names []string
	for i := first; i < end; i += width {
		name := int(binary.LittleEndian.Uint32(image[i+4 : i+8]))
		if name < 0 || name >= len(image) {
			t.Fatalf("invalid name offset %d", name)
		}
		n := bytes.IndexByte(image[name:], 0)
		if n < 0 {
			t.Fatal("unterminated public function name")
		}
		names = append(names, string(image[name:name+n]))
	}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("publics=%v, expected %v", names, want)
	}
}
