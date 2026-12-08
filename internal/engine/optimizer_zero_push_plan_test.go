package engine

import (
	"encoding/binary"
	"testing"
)

// observeZeroPushPlan proves just the local dataflow on previously decoded,
// compiler-emitted CODE with a complete census of static entries. Frame
// allocation and whole-image relocation remain independent caller checks.
// This does not rewrite, or permit compiling an image with this optimization.
func observeZeroPushPlan(code []byte, at int, c stockAddressCensus) (stockCodeMove, bool) {
	const zeroStack, loadStackPRI, pushPRI, pushConst, addrALT = 92, 3, 36, 39, 14
	const maxTransparent = 4
	read := binary.LittleEndian.Uint32
	is := func(pos, width int, op uint32) bool {
		if pos < 0 || pos%4 != 0 || pos > len(code)-width || c.starts[pos] != op {
			return false
		}
		for off := pos; off < pos+width; off += 4 {
			if c.targets[off] != 0 {
				return false
			}
			if _, interior := c.starts[off]; off != pos && interior {
				return false
			}
		}
		return read(code[pos:]) == op
	}
	if len(code)%4 != 0 || at < 0 || at > len(code)-20 || !is(at, 8, zeroStack) ||
		!is(at+8, 8, loadStackPRI) || !is(at+16, 4, pushPRI) {
		return stockCodeMove{}, false
	}
	slot := read(code[at+4:])
	if int32(slot) >= 0 || slot%4 != 0 || slot != read(code[at+12:]) {
		return stockCodeMove{}, false
	}
	end := at + 20
	for pos, n := end, 0; n <= maxTransparent && pos <= len(code)-8; pos, n = pos+8, n+1 {
		if is(pos, 8, loadStackPRI) {
			return stockCodeMove{start: at + 8, end: end, size: 8, logical: len(code)}, true
		}
		if !is(pos, 8, pushConst) && !is(pos, 8, addrALT) {
			break // Includes every branch, call, and PRI reader.
		}
	}
	return stockCodeMove{}, false
}

func TestObserveZeroPushPlan(t *testing.T) {
	// ZERO.S -4; LOAD.S.PRI -4; PUSH.PRI; PUSH.C 42; ADDR.ALT -8; LOAD.S.PRI -12.
	const local = 0xfffffffc
	valid := [...]uint32{92, local, 3, local, 36, 39, 42, 14, 0xfffffff8, 3, 0xfffffff4}
	for _, tc := range []struct {
		name     string
		cell     int
		replace  uint32
		sameSlot bool
		target   int
		at       int
		truncate bool
		want     bool
	}{
		{name: "fallthrough to overwrite", cell: -1, target: -1, want: true},
		{name: "different slot", cell: 3, replace: 0xfffffff8, target: -1},
		{name: "nonlocal frame operand", cell: 1, replace: 4, target: -1, sameSlot: true},
		{name: "misaligned frame operand", cell: 1, replace: 0xfffffffe, target: -1, sameSlot: true},
		{name: "branch into load", cell: -1, target: 8},
		{name: "branch into push", cell: -1, target: 16},
		{name: "entry after pair", cell: -1, target: 20},
		{name: "PRI consumed before kill", cell: 7, replace: 17, target: -1},
		{name: "call before kill", cell: 7, replace: pawnCall, target: -1},
		{name: "no overwrite", cell: 9, replace: 4, target: -1},
		{name: "short final operand", cell: -1, target: -1, truncate: true},
		{name: "unaligned entry", cell: -1, target: -1, at: 2},
		{name: "out of range entry", cell: -1, target: -1, at: int(^uint(0) >> 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := stockAddressCensus{starts: map[int]uint32{}, targets: map[int]int{}}
			var code []byte
			for i, op := range valid {
				if i == tc.cell || tc.sameSlot && i == 3 {
					op = tc.replace
				}
				switch i {
				case 0, 2, 4, 5, 7, 9:
					c.starts[i*4] = op
				}
				code = binary.LittleEndian.AppendUint32(code, op)
			}
			if tc.target >= 0 {
				c.targets[tc.target]++
			}
			if tc.truncate {
				code = code[:len(code)-4]
			}
			plan, ok := observeZeroPushPlan(code, tc.at, c)
			if want := (stockCodeMove{start: 8, end: 20, size: 8, logical: len(code)}); ok != tc.want || ok && plan != want {
				t.Fatalf("plan %+v, accepted %t; want accepted %t", plan, ok, tc.want)
			}
		})
	}
}
