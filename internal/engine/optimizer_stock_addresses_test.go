package engine

import (
	"encoding/binary"
	"testing"
)

type stockReference struct {
	at, operand, to int
	kind            returnJumpTarget
}

type stockAddressCensus struct {
	references                                                 []stockReference
	starts                                                     map[int]uint32
	targets                                                    map[int]int
	calls, branches, switches, caseEdges, nativeCalls, padding int
}

// inspectStockCode walks exactly the pinned assembler's noncompact CODE cells,
// not an opcode byte search. Only fixed-width sc6 parm0/parm1 encodings and
// explicit targets are allowed; dynamic control transfers are not supported.
// The caller has already checked the image envelope and raw-emission status.
func inspectStockCode(t *testing.T, code []byte, publicTargets []int, cip uint32, nativeCount int) stockAddressCensus {
	t.Helper()
	c := stockAddressCensus{starts: make(map[int]uint32), targets: make(map[int]int)}
	read := binary.LittleEndian.Uint32
	var prev uint32
	for at := 0; at < len(code); {
		if len(code)-at < 4 {
			t.Fatalf("partial CODE cell at %#x", at)
		}
		op := read(code[at:])
		width := 4
		add := func(operand int, kind returnJumpTarget) {
			if len(code)-operand < 4 {
				t.Fatalf("truncated target at %#x", operand)
			}
			c.references = append(c.references, stockReference{at, operand, int(read(code[operand:])), kind})
		}
		if c.padding != 0 && op != pawnNOP {
			t.Fatalf("non-padding opcode %d after trailer at %#x", op, at)
		}
		switch op {
		case 9, 23, 25, 27, 33, 34, 35, 36, 37, 42, 43, 46, 47, 48, 65, 66, 67, 72, 73,
			74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 89, 90, 93, 94, 95, 96,
			97, 98, 99, 100, 101, 102, 103, 104, 107, 108, 111, 112, 113, 116, 131, 132, 137:
		case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22,
			24, 26, 28, 29, 30, 38, 39, 40, 41, 44, 45, 68, 69, 70, 71, 87, 88, 91, 92,
			105, 106, 109, 110, 114, 115, 117, 118, 119, 120, 121, 133:
			width = 8 // Ordinary immediate, frame or DATA operand; never a static code target.
		case pawnCall:
			width = 8
			add(at+4, targetProcedure)
			c.calls++
		case pawnJump, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64:
			width = 8
			add(at+4, targetInstruction)
			c.branches++
		case pawnSwitch:
			width = 8
			add(at+4, targetCaseTable)
			c.switches++
		case pawnCaseTable:
			if len(code)-at < 12 {
				t.Fatalf("truncated case table at %#x", at)
			}
			n := int(read(code[at+4:]))
			if n < 0 || n > (len(code)-at-12)/8 {
				t.Fatalf("bad case count %d at %#x", n, at)
			}
			width = 12 + n*8
			add(at+8, targetInstruction)
			for i := 0; i < n; i++ {
				add(at+16+i*8, targetInstruction)
			}
			c.caseEdges += n + 1
		case 123: // SYSREQ.C is a native-table ordinal, not a byte offset.
			width = 8
			if len(code)-at < width || read(code[at+4:]) >= uint32(nativeCount) {
				t.Fatalf("invalid native ordinal at %#x", at)
			}
			c.nativeCalls++
		case pawnNOP:
			if c.padding == 0 && prev != pawnRetn && prev != pawnHalt {
				t.Fatalf("unexpected NOP at %#x", at)
			}
			c.padding += 4
		default:
			t.Fatalf("unsupported opcode %d at %#x", op, at)
		}
		if len(code)-at < width {
			t.Fatalf("truncated opcode %d at %#x", op, at)
		}
		c.starts[at] = op
		prev, at = op, at+width
	}
	checkTarget := func(r stockReference) {
		op, ok := c.starts[r.to]
		if !ok || op == pawnNOP ||
			(r.kind == targetProcedure && op != pawnProc) ||
			(r.kind == targetCaseTable && op != pawnCaseTable) ||
			(r.kind == targetInstruction && op == pawnCaseTable) {
			t.Fatalf("reference from %#x targets unexpected CODE offset %#x (opcode %d, kind %d)", r.at, r.to, op, r.kind)
		}
		c.targets[r.to]++
	}
	for _, r := range c.references {
		checkTarget(r)
	}
	for _, target := range publicTargets {
		checkTarget(stockReference{-1, -1, target, targetProcedure})
	}
	if cip != ^uint32(0) {
		checkTarget(stockReference{-1, -1, int(cip), targetProcedure})
	}
	return c
}
