package engine

import (
	"encoding/binary"
	"fmt"
	"testing"
)

type stockPublicAddress struct {
	fileSlot int
	to       int
}

// stockCodeMove only projects positions in the decoded, unpadded CODE.
// No old cell in the replacement span is a mapping of the new instruction.
type stockCodeMove struct {
	start, end, size, logical int
}

func (m stockCodeMove) mapCell(at int) (int, error) {
	if at < 0 || at >= m.logical || at%4 != 0 {
		return 0, fmt.Errorf("not a logical CODE cell: %#x", at)
	}
	if at >= m.start && at < m.end {
		return 0, fmt.Errorf("CODE cell %#x in replacement span", at)
	}
	if at >= m.end {
		at -= m.end - m.start - m.size
	}
	return at, nil
}

func (m stockCodeMove) reference(r stockReference) (stockReference, error) {
	mapped := r
	for _, cell := range []struct {
		old int
		to  *int
	}{{r.at, &mapped.at}, {r.operand, &mapped.operand}, {r.to, &mapped.to}} {
		v, err := m.mapCell(cell.old)
		if err != nil {
			return stockReference{}, err
		}
		*cell.to = v
	}
	if mapped.operand-mapped.at != r.operand-r.at {
		return stockReference{}, fmt.Errorf("operand at %#x crosses replacement span", r.operand)
	}
	return mapped, nil
}

func checkStockZeroPushPlan(t *testing.T, image []byte, cod, logical, align, at int, c stockAddressCensus, publics []stockPublicAddress) {
	t.Helper()
	m := stockCodeMove{start: at + 8, end: at + 20, size: 8, logical: logical}
	if m.start != 0x39ac || m.end != 0x39b8 ||
		c.starts[m.start] != 3 || c.starts[m.start+8] != 36 || c.starts[m.end] != 39 {
		t.Fatal("replacement must cover exactly LOAD.S.PRI and PUSH.PRI")
	}
	project := func(v int) int {
		if v >= 0x39b8 {
			return v - 4
		}
		return v
	}
	newLogical := m.logical - (m.end - m.start - m.size)
	newPadded := (newLogical + align - 1) &^ (align - 1)
	if newLogical != 36628 || (align == 4 && newPadded != 36628) ||
		(align == 16 && newPadded != 36640) || project(m.end) != m.start+m.size {
		t.Fatalf("unexpected projected CODE: logical=%d padded=%d", newLogical, newPadded)
	}
	for _, boundary := range []int{m.start - 4, m.end, logical - 4} {
		if mapped, err := m.mapCell(boundary); err != nil || mapped != project(boundary) {
			t.Fatalf("boundary %#x: got %#x (%v)", boundary, mapped, err)
		}
	}
	read := binary.LittleEndian.Uint32
	seen, newSlots := make(map[int]bool), make(map[int]bool)
	movedSlots, movedTargets, tableOperands := 0, 0, 0
	for _, r := range c.references {
		mapped, err := m.reference(r)
		if err != nil || mapped.at != project(r.at) || mapped.operand != project(r.operand) ||
			mapped.to != project(r.to) || mapped.kind != r.kind || int(read(image[cod+r.operand:])) != r.to ||
			seen[r.operand] || newSlots[mapped.operand] {
			t.Fatalf("bad or duplicate projection: %+v -> %+v (%v)", r, mapped, err)
		}
		seen[r.operand], newSlots[mapped.operand] = true, true
		if mapped.operand != r.operand {
			movedSlots++
		}
		if mapped.to != r.to {
			movedTargets++
		}
		if c.starts[r.at] == pawnCaseTable {
			tableOperands++
		}
	}
	if len(seen) != 480 || tableOperands != 4 || movedSlots != 333 || movedTargets != 328 {
		t.Fatalf("incomplete projection: %d operands, %d table operands, %d moved slots, %d moved targets",
			len(seen), tableOperands, movedSlots, movedTargets)
	}
	if len(publics) != 22 || read(image[28:]) != ^uint32(0) {
		t.Fatal("unexpected public table or entry-point sentinel")
	}
	movedPublics := 0
	for i, entry := range publics {
		// Slot stays at the same file offset; value addresses CODE.
		to, err := m.mapCell(entry.to)
		if err != nil || to != project(entry.to) || entry.fileSlot != int(read(image[32:]))+8*i ||
			int(read(image[entry.fileSlot:])) != entry.to || c.starts[entry.to] != pawnProc {
			t.Fatalf("bad public slot or address: %+v -> %#x (%v)", entry, to, err)
		}
		if to != entry.to {
			movedPublics++
		}
	}
	if movedPublics != 10 {
		t.Fatalf("expected 10 moved public targets, got %d", movedPublics)
	}
	t.Logf("stock DoD plan: moved %d/480 CODE operands, %d/480 CODE targets and %d/22 public targets; hypothetical padded CODE %d bytes",
		movedSlots, movedTargets, movedPublics, newPadded)
}

func TestStockCodeMoveRejectsUnmappableReferences(t *testing.T) {
	m := stockCodeMove{start: 16, end: 28, size: 8, logical: 48}
	for _, r := range []stockReference{
		{at: 4, operand: 8, to: 16},  // target inside the removed span
		{at: 12, operand: 16, to: 4}, // operand inside the removed span
		{at: 12, operand: 28, to: 4}, // reference crosses the removed span
		{at: 12, operand: 14, to: 4}, // misaligned operand
		{at: 4, operand: 8, to: 48},  // target in the trailer
	} {
		if _, err := m.reference(r); err == nil {
			t.Errorf("accepted unmappable reference %+v", r)
		}
	}
}
