package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
)

// Exercise the one proven DoD fixture, never arbitrary images or the CLI.
func verifyStockDoDRewrite(t *testing.T, image []byte, origin rawEmissionStatus, align, at int, c stockAddressCensus, publics []stockPublicAddress) {
	t.Helper()
	read := binary.LittleEndian.Uint32
	put := binary.LittleEndian.PutUint32
	u16 := binary.LittleEndian.Uint16
	if origin != rawEmissionAbsent || (align != 4 && align != 16) || len(image) < 56 || len(image) > 1<<20 ||
		u16(image[4:]) != 0xf1e0 || image[6] != 8 || image[7] != 8 ||
		u16(image[8:]) != 0x10 || u16(image[10:]) != 8 || read(image[28:]) != ^uint32(0) {
		t.Fatal("expected pinned plain AMX envelope")
	}
	cod, dat, hea, stp := int(read(image[12:])), int(read(image[16:])), int(read(image[20:])), int(read(image[24:]))
	if int(read(image)) != len(image) || hea != len(image) || cod < 56 || cod >= dat || dat > hea || hea > stp ||
		cod%4 != 0 || (dat-cod)%align != 0 || (hea-dat)%align != 0 || (stp-hea)%align != 0 {
		t.Fatal("invalid fixture CODE/DATA/heap/stack layout")
	}
	oldLogical := dat - cod - c.padding
	m := stockCodeMove{start: at + 8, end: at + 20, size: 8, logical: oldLogical}
	if m.start != 0x39ac || m.end != 0x39b8 || oldLogical != 36632 || c.padding < 0 || c.padding >= align ||
		c.starts[at] != 92 || c.starts[m.start] != 3 || c.starts[m.start+8] != 36 || c.starts[m.end] != 39 {
		t.Fatal("unexpected pinned rewrite span")
	}
	newLogical := oldLogical - 4
	newPadded := (newLogical + align - 1) &^ (align - 1)
	delta := newPadded - (dat - cod)
	if (align == 4 && delta != -4) || (align == 16 && delta != 0) {
		t.Fatalf("unexpected padded delta %d for A%d", delta, align)
	}

	newImage := make([]byte, 0, len(image)+delta)
	newImage = append(newImage, image[:cod+m.start]...)
	newImage = binary.LittleEndian.AppendUint32(newImage, 39) // PUSH.C
	newImage = binary.LittleEndian.AppendUint32(newImage, 0)
	newImage = append(newImage, image[cod+m.end:cod+oldLogical]...)
	for len(newImage) < cod+newPadded {
		newImage = binary.LittleEndian.AppendUint32(newImage, pawnNOP)
	}
	newImage = append(newImage, image[dat:]...)
	for _, field := range []int{0, 16, 20, 24} {
		put(newImage[field:], uint32(int(read(image[field:]))+delta))
	}

	expected := make([]stockReference, 0, len(c.references))
	for _, ref := range c.references {
		mapped, err := m.reference(ref)
		if err != nil {
			t.Fatal(err)
		}
		put(newImage[cod+mapped.operand:], uint32(mapped.to))
		expected = append(expected, mapped)
	}
	var targets []int
	for _, p := range publics {
		to, err := m.mapCell(p.to)
		if err != nil {
			t.Fatal(err)
		}
		put(newImage[p.fileSlot:], uint32(to))
		targets = append(targets, to)
	}

	// Normalize only the authorized header/public-address fields when proving
	// the pre-CODE envelope unchanged. This also covers all native metadata.
	envelope := bytes.Clone(newImage[:cod])
	for _, field := range []int{0, 16, 20, 24} {
		put(envelope[field:], read(image[field:]))
	}
	for i, p := range publics {
		if int(read(newImage[p.fileSlot:])) != targets[i] {
			t.Fatalf("public slot not rewritten: %#x", p.fileSlot)
		}
		put(envelope[p.fileSlot:], uint32(p.to))
	}
	newDat := cod + newPadded
	if len(newImage) != len(image)+delta || int(read(newImage)) != len(newImage) ||
		int(read(newImage[16:])) != newDat || int(read(newImage[20:])) != len(newImage) ||
		int(read(newImage[24:])) != stp+delta || !bytes.Equal(envelope, image[:cod]) ||
		!bytes.Equal(newImage[newDat:], image[dat:]) {
		t.Fatal("rewritten header, table metadata, or DATA disagrees with fixture")
	}

	newCode := newImage[cod:newDat]
	observed := inspectStockCode(t, newCode, targets, read(newImage[28:]), int(read(image[40:])-read(image[36:]))/8)
	if !slices.Equal(observed.references, expected) || observed.padding != newPadded-newLogical ||
		observed.nativeCalls != c.nativeCalls || observed.calls != c.calls || observed.branches != c.branches ||
		observed.switches != c.switches || observed.caseEdges != c.caseEdges ||
		observed.starts[m.start] != 39 || read(newCode[m.start+4:]) != 0 ||
		len(observed.starts)-observed.padding/4 != len(c.starts)-c.padding/4-1 {
		t.Fatal("independent decode disagrees with projected stock CODE")
	}
	for old, op := range c.starts {
		if old >= oldLogical || (old >= m.start && old < m.end) {
			continue
		}
		pos, err := m.mapCell(old)
		if actual, ok := observed.starts[pos]; err != nil || !ok || actual != op {
			t.Fatalf("instruction %#x did not relocate to %#x", old, pos)
		}
		// Native operands are never relocated as addresses.
		if op == 123 && read(newCode[pos+4:]) != read(image[cod+old+4:]) {
			t.Fatalf("native ordinal changed at %#x", old)
		}
	}
	t.Logf("stock DoD fixture rewrite A%d: logical CODE %d -> %d, padded CODE %d -> %d, DATA unchanged",
		align, oldLogical, newLogical, dat-cod, newPadded)
	beforePackage, afterPackage := packageStockDoDFixture(t, image), packageStockDoDFixture(t, newImage)
	t.Logf("stock DoD AMXX container A%d: %d -> %d bytes (delta %+d, compression included)",
		align, len(beforePackage), len(afterPackage), len(afterPackage)-len(beforePackage))
	if vm := os.Getenv("AMXX_RETURN_JUMP_VM_CHECK"); vm != "" {
		verifyStockDoDOriginalVM(t, vm, beforePackage, afterPackage)
	}
}

func packageStockDoDFixture(t *testing.T, image []byte) []byte {
	t.Helper()
	var plugin bytes.Buffer
	if err := amxx.WritePlugin(&plugin, image); err != nil {
		t.Fatal(err)
	}
	return plugin.Bytes()
}

func verifyStockDoDOriginalVM(t *testing.T, vm string, before, after []byte) {
	t.Helper()
	dir := t.TempDir()
	run := func(name string, plugin []byte) []byte {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, plugin, 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, vm, path, "--stock-dod")
		if runner := os.Getenv("AMXX_VM_RUNNER"); runner != "" {
			cmd = exec.CommandContext(ctx, runner, vm, path, "--stock-dod")
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("original VM rejected %s: %v\n%s", name, err, out)
		}
		if len(bytes.TrimSpace(out)) == 0 {
			t.Fatalf("original VM emitted no trace for %s", name)
		}
		return out
	}
	want, got := run("before.amxx", before), run("after.amxx", after)
	if !bytes.Equal(want, got) {
		t.Fatalf("original VM fixture trace changed:\nBEFORE\n%s\nAFTER\n%s", want, got)
	}
	t.Logf("original VM stock DoD round_end traces match:\n%s", got)
}
