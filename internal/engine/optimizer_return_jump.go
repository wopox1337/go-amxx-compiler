package engine

import "encoding/binary"

const (
	pawnHalt      = 120
	pawnProc      = 46
	pawnRetn      = 48
	pawnCall      = 49
	pawnJump      = 51
	pawnSwitch    = 129
	pawnCaseTable = 130
	pawnNOP       = 134
)

type returnJumpTarget uint8

const (
	targetInstruction returnJumpTarget = iota
	targetProcedure
	targetCaseTable
)

type returnJumpReference struct {
	operand int
	kind    returnJumpTarget
}

// pruneReturnJumps is a feasibility pass for the observed compiler output,
// not a decoder for external AMX files. Only the private opt-in memory-backed
// compile pass can apply it. The deliberately narrow subset excludes debug, compact, state
// dispatch, indirect control flow, and unknown opcode/metadata forms.
func pruneReturnJumps(image []byte, origin rawEmissionStatus, alignment int) ([]byte, bool) {
	const headerSize, uncompactNoChecks, imageLimit = 56, 0x10, 1 << 20
	u16, u32 := binary.LittleEndian.Uint16, binary.LittleEndian.Uint32
	put := binary.LittleEndian.PutUint32
	if origin != rawEmissionAbsent || alignment < 4 || alignment%4 != 0 || len(image) < headerSize || len(image) > imageLimit ||
		u16(image[4:]) != 0xf1e0 || image[6] != 8 || image[7] != 8 ||
		u16(image[8:]) != uncompactNoChecks || u16(image[10:]) != 8 {
		return image, false
	}
	size, cod, dat, hea, stp := int(u32(image)), int(u32(image[12:])),
		int(u32(image[16:])), int(u32(image[20:])), int(u32(image[24:]))
	first, end := int(u32(image[32:])), int(u32(image[36:]))
	if size != len(image) || size != hea || dat < cod || hea < dat || stp < hea ||
		first != headerSize || end < first || cod < end || (end-first)%8 != 0 ||
		cod%4 != 0 || (dat-cod)%alignment != 0 || (hea-dat)%alignment != 0 || (stp-hea)%alignment != 0 || dat == cod {
		return image, false
	}
	for pos := 40; pos <= 52; pos += 4 {
		// Native, library, pubvar and tag tables are outside this subset.
		if u32(image[pos:]) != uint32(end) {
			return image, false
		}
	}

	code := image[cod:dat]
	var refs []returnJumpReference
	starts := make(map[int]uint32)
	var order, candidates []int
	terminal := func(op uint32) bool {
		return op == pawnRetn || op == pawnJump || op == pawnHalt || op == pawnCaseTable
	}
	var previous uint32
	var padding bool
	for at := 0; at < len(code); {
		op := u32(code[at:])
		width := 4
		if padding && op != pawnNOP {
			return image, false
		}
		switch op {
		case pawnNOP:
			// The trailer can pad the code with NOPs. Preserve only a
			// trailing run after a terminal instruction, never a target.
			if !padding && !terminal(previous) {
				return image, false
			}
			padding = true
		case 23, 25, 27, 33, 34, 36, 43, pawnProc, pawnRetn, 74, 78, 81, 89:
			// Operand-free instructions used by the plain benchmark.
		case 1, 3, 4, 11, 12, 14, 17, 39, 41, 44, 87, 88, 110, 119, pawnHalt:
			width = 8 // Non-code operand.
		case pawnCall:
			width = 8
			refs = append(refs, returnJumpReference{at + 4, targetProcedure})
		case pawnJump, 53, 61, 64:
			width = 8
			refs = append(refs, returnJumpReference{at + 4, targetInstruction})
		case pawnSwitch:
			width = 8
			refs = append(refs, returnJumpReference{at + 4, targetCaseTable})
		case pawnCaseTable:
			if len(code)-at < 12 {
				return image, false
			}
			n := int(u32(code[at+4:]))
			if n < 0 || n > (len(code)-at-12)/8 {
				return image, false
			}
			width = 12 + n*8 // Header, default, and one key/address pair per arm.
			refs = append(refs, returnJumpReference{at + 8, targetInstruction})
			for i := 0; i < n; i++ {
				refs = append(refs, returnJumpReference{at + 16 + i*8, targetInstruction})
			}
		default:
			return image, false
		}
		if width > len(code)-at ||
			(at == 0 && op != pawnHalt) ||
			(at != 0 && (op == pawnCaseTable || op == pawnProc) && !terminal(previous) && previous != pawnSwitch) {
			return image, false
		}
		starts[at] = op
		order = append(order, at)
		if previous == pawnRetn && op == pawnJump {
			candidates = append(candidates, at)
		}
		previous, at = op, at+width
	}
	if len(candidates) == 0 || !terminal(previous) && !padding {
		return image, false
	}

	roots := make(map[int]bool)
	mark := func(at int, kind returnJumpTarget) bool {
		op, ok := starts[at]
		if !ok ||
			(kind == targetProcedure && op != pawnProc) ||
			(kind == targetInstruction && (op == pawnCaseTable || op == pawnProc || op == pawnNOP)) ||
			(kind == targetCaseTable && op != pawnCaseTable) {
			return false
		}
		roots[at] = true
		return true
	}
	for _, ref := range refs {
		if !mark(int(u32(code[ref.operand:])), ref.kind) {
			return image, false
		}
	}
	cip := u32(image[28:])
	if cip != ^uint32(0) && !mark(int(cip), targetProcedure) {
		return image, false
	}
	for at := first; at < end; at += 8 {
		if !mark(int(u32(image[at:])), targetProcedure) {
			return image, false
		}
	}

	removed := make(map[int]bool)
	for _, at := range candidates {
		if !roots[at] {
			removed[at] = true
		}
	}
	delta := len(removed) * 8
	// Removing whole alignment units preserves the original section
	// padding and the legacy header offsets' residues without adding new
	// instructions or moving data-relative addresses.
	if delta == 0 || delta%alignment != 0 {
		return image, false
	}

	offsets := make(map[int]int, len(order))
	newCode := make([]byte, 0, len(code)-delta)
	for i, at := range order {
		if removed[at] {
			continue
		}
		next := len(code)
		if i+1 < len(order) {
			next = order[i+1]
		}
		offsets[at] = len(newCode)
		newCode = append(newCode, code[at:next]...)
	}
	// References can be nested in a case table; each retains the offset within
	// its own instruction. A deleted JMP's own reference is discarded.
	owner := 0
	for _, ref := range refs {
		for owner+1 < len(order) && order[owner+1] <= ref.operand {
			owner++
		}
		from := order[owner]
		if !removed[from] {
			pos := offsets[from] + ref.operand - from
			put(newCode[pos:], uint32(offsets[int(u32(code[ref.operand:]))]))
		}
	}
	out := make([]byte, 0, len(image)-delta)
	out = append(out, image[:cod]...)
	out = append(out, newCode...)
	out = append(out, image[dat:]...)
	for _, field := range []int{0, 16, 20, 24} {
		put(out[field:], u32(image[field:])-uint32(delta))
	}
	if cip != ^uint32(0) {
		put(out[28:], uint32(offsets[int(cip)]))
	}
	for at := first; at < end; at += 8 {
		put(out[at:], uint32(offsets[int(u32(image[at:]))]))
	}
	return out, true
}
