package compat

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"testing"
)

// Independent expectations for the trusted vm_optimizer_effects.sma. All
// code offsets come from the staged instruction widths, not from either
// the offset comments or the generated debug chunk.
func requireStagedEffectsDebug(t *testing.T, image []byte, layout stagedOrdinaryLayout) {
	t.Helper()
	u16, u32 := binary.LittleEndian.Uint16, binary.LittleEndian.Uint32
	end := debugEnd(t, image) // Bounds-check all records before reading fields.
	start := int(u32(image))
	if u16(image[8:])&2 == 0 || start < 56 || start > end-22 {
		t.Fatal("missing debug chunk")
	}
	chunk := image[start:end]
	if int(u32(chunk)) != len(chunk) {
		t.Fatal("debug chunk size disagrees with its records")
	}
	header, records := chunk[:22], chunk[22:]
	readName := func() string {
		t.Helper()
		name, rest, ok := bytes.Cut(records, []byte{0})
		if !ok {
			t.Fatal("unterminated debug name")
		}
		records = rest
		return string(name)
	}
	pair, effects, codeEnd := layout.procedures["pair"], layout.procedures["optimizer_effects"], uint32(len(layout.code))
	if pair == 0 || effects <= pair || codeEnd <= effects || u16(header[10:]) != 1 || u32(records) != pair {
		t.Fatal("source file record does not start at the first fixture procedure")
	}
	records = records[4:]
	if name := filepath.Base(readName()); name != "fixture.sma" {
		t.Fatalf("unexpected debug source file %q", name)
	}

	// AMX debug line numbers are zero-based. The offsets point to each
	// staged BREAK, not to the subsequent instruction or a packed offset.
	lines := []uint32{5, 6, 9, 10, 11, 12, 13, 15, 16, 17, 19}
	if int(u16(header[12:])) != len(lines) || len(layout.checkpoints) != len(lines) {
		t.Fatal("fixture line table or checkpoint count changed")
	}
	for i, line := range lines {
		if addr, actual := u32(records), u32(records[4:]); addr != layout.checkpoints[i] || actual != line {
			t.Fatalf("line record %d: line %d at %#x, expected line %d at %#x",
				i, actual, addr, line, layout.checkpoints[i])
		}
		records = records[8:]
	}

	type symbol struct {
		address, start, end uint32
		kind, class         byte
	}
	const variable, function, global, local = 1, 9, 0, 1
	// The scalar storage locations below are data/frame-relative. Only
	// function addresses and scope starts/ends are code-relative. Locals
	// declared after a BREAK enter scope immediately after that instruction.
	expected := map[string]symbol{
		"pair":              {pair, pair, effects, function, global},
		"optimizer_effects": {effects, effects, codeEnd, function, global},
		"left":              {12, pair, effects, variable, local},
		"right":             {16, pair, effects, variable, local},
		"mode":              {12, effects, codeEnd, variable, local},
		"local":             {0xfffffffc, layout.checkpoints[3] + 4, codeEnd, variable, local},
		"value":             {0xfffffff8, layout.checkpoints[7] + 4, codeEnd, variable, local},
		"shared":            {0, pair, codeEnd, variable, global},
	}
	if int(u16(header[14:])) != len(expected) {
		t.Fatal("fixture symbol count changed")
	}
	for range u16(header[14:]) {
		actual := symbol{u32(records), u32(records[6:]), u32(records[10:]), records[14], records[15]}
		if u16(records[16:]) != 0 {
			t.Fatal("fixture symbol unexpectedly has array dimensions")
		}
		records = records[18:]
		name := readName()
		want, known := expected[name]
		if !known || actual != want {
			t.Fatalf("debug symbol %q: got %+v, want %+v (known=%v)", name, actual, want, known)
		}
		delete(expected, name)
	}
}
