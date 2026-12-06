package compat

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"strings"
	"testing"
)

// These are the boundaries of the inherited optimizer, not expectations for
// exact instruction sequences after an explicitly enabled new optimization.
func TestInheritedOptimizerContract(t *testing.T) {
	compiler := buildCompiler(t)
	const program = `native observe(value);
public probe(left, right) {
    return left + right + 7;
}
public watch(value) {
    return observe(value) * 0;
}
public sum() {
    return 40 + 2;
}
public checked(index) {
    new values[2] = { 1, 2 };
    return values[index];
}
`
	for _, mode := range []struct {
		flag            string
		peephole, debug bool
		bounds          bool
	}{
		{"-d0", true, false, false},
		{"-d1", true, false, true},
		{"-d2", true, true, true},
		{"-d3", false, true, true},
	} {
		t.Run(mode.flag, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "optimizer.sma"), program)
			r := runCompiler(t, compiler, dir, []string{"optimizer.sma", mode.flag, "-a", "-oresult"})
			asm := string(r.files["result.asm"])
			if r.exit != 0 || asm == "" {
				t.Fatalf("assembly exit %d: %s", r.exit, r.stdout)
			}
			assertContains := func(token string, want bool) {
				t.Helper()
				if strings.Contains(asm, token) != want {
					t.Errorf("assembly contains %q: want %t\n%s", token, want, asm)
				}
			}
			assertContains("\tadd.c 7\n", mode.peephole)
			assertContains("\tconst.alt 7\n\tadd\n", !mode.peephole)
			assertContains("\tconst.pri 2a\n", true) // front-end folding even at -d3
			assertContains("\tsysreq.c 0\t; observe\n", true)
			assertContains("\tbounds 1\n", mode.bounds)
			assertContains("\tbreak\t;", mode.bounds)

			r = runCompiler(t, compiler, dir, []string{"optimizer.sma", mode.flag, "-C-", "-oresult"})
			if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
				t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
			}
			_, image := decodePlugin(t, r.files["result.amxx"])
			checkOptimizerDebug(t, image, mode.debug)
		})
	}
}

func checkOptimizerDebug(t *testing.T, image []byte, want bool) {
	t.Helper()
	const debugFlag = 2
	get32 := func(data []byte) int { return int(binary.LittleEndian.Uint32(data)) }
	get16 := func(data []byte) int { return int(binary.LittleEndian.Uint16(data)) }
	if len(image) < 56 || (get16(image[8:])&debugFlag != 0) != want {
		t.Fatalf("AMX debug header flag: want %t", want)
	}
	if !want {
		return
	}
	end := get32(image)
	if end < 56 || end > len(image)-22 {
		t.Fatalf("invalid debug chunk offset %d", end)
	}
	dbg := image[end:]
	if get32(dbg) != len(dbg) || get16(dbg[4:]) != 0xf1ef {
		t.Fatalf("invalid debug chunk header")
	}
	files, lines := get16(dbg[10:]), get16(dbg[12:])
	if files != 1 || lines == 0 {
		t.Fatalf("debug chunk has %d files, %d lines", files, lines)
	}
	nameEnd := bytes.IndexByte(dbg[26:], 0)
	if nameEnd < 0 || !strings.HasSuffix(string(dbg[26:26+nameEnd]), "optimizer.sma") {
		t.Fatalf("debug chunk does not reference optimizer.sma")
	}
	cod, dat := get32(image[12:]), get32(image[16:])
	next := 27 + nameEnd
	if cod < 56 || dat < cod || dat > end || next+8*lines > len(dbg) {
		t.Fatal("invalid code or line table range")
	}
	const breakOpcode = 137
	seen := map[int]bool{}
	prev := -1
	for i := 0; i < lines; i++ {
		addr, line := get32(dbg[next:]), get32(dbg[next+4:])
		next += 8
		if addr < 0 || addr < prev || addr%4 != 0 || addr+4 > dat-cod ||
			get32(image[cod+addr:]) != breakOpcode {
			t.Fatalf("invalid BREAK origin: code+%d, source line %d", addr, line+1)
		}
		prev = addr
		seen[line+1] = true // on disk source line numbers are zero-based
	}
	for _, source := range []int{3, 6, 9, 13} {
		if !seen[source] {
			t.Errorf("missing debug mapping for source line %d", source)
		}
	}
}
