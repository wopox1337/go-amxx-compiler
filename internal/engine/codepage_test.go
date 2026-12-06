package engine

import (
	"encoding/binary"
	"testing"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func TestParseCodepageEntry(t *testing.T) {
	for _, tc := range []struct {
		row  string
		a, b uint32
		n    int32
	}{
		{"0x41 0x0041", 65, 65, 2},
		{"0x81 # lead", 129, 0, 1},
		{"0X8140\t+0x3000", 0x8140, 0x3000, 2},
		{" 017 31\r\n", 15, 31, 2},
		{"0X31 -010", 49, ^uint32(7), 2},
		{"0x81 -1", 129, ^uint32(0), 2},
		{"08 9", 0, 8, 2},
		{"1+2", 1, 2, 2},
		{"0x 0x1", 0, 1, 2},
		{"0xg", 0, 0, 1},
		{"123 junk 42", 123, 0, 1},
		{" \t", 0, 0, -1},
		{"-", 0, 0, 0},
		{"# comment", 0, 0, 0},
	} {
		a, b, n := parseCodepageEntry(tc.row)
		if a != tc.a || b != tc.b || n != tc.n {
			t.Errorf("%q: got %d,%d (%d), want %d,%d (%d)", tc.row, a, b, n, tc.a, tc.b, tc.n)
		}
	}
}

func TestScanCompilerCodepageEntryRetainsDBCSLead(t *testing.T) {
	tls := libc.NewTLS()
	defer tls.Close()
	slots := tls.Alloc(8)
	defer tls.Free(8)
	mem := libc.GoBytes(slots, 8)
	scan := func(text string) int32 {
		t.Helper()
		address, err := libc.CStringFor(tls, text)
		if err != nil {
			t.Fatal(err)
		}
		defer libc.Xfree(tls, address)
		return scanCompilerCodepageEntry(address, slots, slots+4)
	}
	binary.LittleEndian.PutUint32(mem[4:], 0xfffe)
	if n := scan("0x81"); n != 1 || binary.LittleEndian.Uint32(mem) != 0x81 || binary.LittleEndian.Uint32(mem[4:]) != 0xfffe {
		t.Fatalf("single numeric field must leave lead marker unchanged: % x (%d)", mem, n)
	}
	if n := scan("0x8140 0x3000"); n != 2 || binary.LittleEndian.Uint32(mem) != 0x8140 || binary.LittleEndian.Uint32(mem[4:]) != 0x3000 {
		t.Fatalf("double numeric field must write both cells: % x (%d)", mem, n)
	}
	if n := scan("  "); n != -1 || binary.LittleEndian.Uint32(mem) != 0x8140 || binary.LittleEndian.Uint32(mem[4:]) != 0x3000 {
		t.Fatalf("end of input must leave both cells unchanged: % x (%d)", mem, n)
	}
}
