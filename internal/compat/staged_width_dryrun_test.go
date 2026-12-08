package compat

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

type dryRunAddressKind uint8

const (
	dryRunExecutable dryRunAddressKind = iota
	dryRunScopeEnd
	dryRunStorage
)

type dryRunAddress struct {
	kind dryRunAddressKind
	old  uint32
}

// dryRunRemoveConstantReload models one planned width change for a synthetic
// ordinary-code fixture, not an optimizer or a decoder for external binaries.
// The only supported edit is deleting the second of two identical immediately
// adjacent CONST.PRI instructions. The caller must supply all external
// code anchors; this probe does not discover them from an AMX image.
func dryRunRemoveConstantReload(code []byte, remove uint32, refs []dryRunAddress) ([]byte, []uint32, error) {
	const proc, retn, call, jump, jzer, halt, checkpoint, constPri = 46, 48, 49, 51, 53, 120, 137, 11
	u32 := binary.LittleEndian.Uint32
	if len(code)%4 != 0 || uint64(len(code)) > uint64(^uint32(0)) {
		return nil, nil, fmt.Errorf("invalid logical code size")
	}
	starts := map[uint32]uint32{}
	var links []uint32
	var prior uint32
	validEdit := false
	for at := uint32(0); at < uint32(len(code)); {
		op := u32(code[at:])
		width := uint32(4)
		switch op {
		case proc, retn, checkpoint:
		case halt, constPri:
			width = 8
		case call, jump, jzer:
			width = 8
			links = append(links, at+4)
		default:
			return nil, nil, fmt.Errorf("unsupported opcode %d", op)
		}
		if uint32(len(code))-at < width {
			return nil, nil, fmt.Errorf("truncated instruction")
		}
		starts[at] = op
		if at == remove && op == constPri && at != 0 && starts[prior] == constPri &&
			u32(code[prior+4:]) == u32(code[at+4:]) {
			validEdit = true
		}
		prior, at = at, at+width
	}
	if !validEdit {
		return nil, nil, fmt.Errorf("not a repeated constant reload")
	}

	project := func(kind dryRunAddressKind, old uint32) (uint32, error) {
		if kind == dryRunStorage {
			return old, nil
		}
		_, instruction := starts[old]
		switch kind {
		case dryRunExecutable:
			if !instruction || old == remove {
				return 0, fmt.Errorf("execution target %#x would not survive", old)
			}
		case dryRunScopeEnd:
			// Exclusive end boundaries can share the removal boundary;
			// they need not refer to an executable instruction.
			if !instruction && old != uint32(len(code)) {
				return 0, fmt.Errorf("invalid exclusive scope end %#x", old)
			}
		default:
			return 0, fmt.Errorf("unknown address kind")
		}
		if old > remove {
			return old - 8, nil
		}
		return old, nil
	}

	out := append(append(make([]byte, 0, len(code)-8), code[:remove]...), code[remove+8:]...)
	for _, operand := range links {
		target, err := project(dryRunExecutable, u32(code[operand:]))
		if err != nil {
			return nil, nil, err
		}
		if operand > remove {
			operand -= 8
		}
		binary.LittleEndian.PutUint32(out[operand:], target)
	}
	addresses := make([]uint32, 0, len(refs))
	for _, ref := range refs {
		addr, err := project(ref.kind, ref.old)
		if err != nil {
			return nil, nil, err
		}
		addresses = append(addresses, addr)
	}
	return out, addresses, nil
}

func TestOrdinaryWidthChangeDryRun(t *testing.T) {
	const full = `CODE
halt 0
proc ; prefix
const.pri 7
const.pri 7
retn
proc ; main
break
jzer 1
call helper
jump 2
l.1
const.pri 2
l.2
retn
proc ; helper
const.pri 3
retn
`
	old, err := reconstructStagedOrdinaryLayout([]byte(full))
	if err != nil {
		t.Fatal(err)
	}
	independent, err := reconstructStagedOrdinaryLayout([]byte(strings.Replace(full,
		"const.pri 7\nconst.pri 7", "const.pri 7", 1)))
	if err != nil {
		t.Fatal(err)
	}
	refs := []dryRunAddress{
		{dryRunExecutable, old.procedures["main"]},
		{dryRunExecutable, old.procedures["helper"]},
		{dryRunExecutable, old.checkpoints[0]},
		{dryRunScopeEnd, 20},
		{dryRunScopeEnd, uint32(len(old.code))},
		{dryRunStorage, 0},
		{dryRunStorage, 0xfffffffc},
	}
	got, addresses, err := dryRunRemoveConstantReload(old.code, 20, refs)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(old.code)-8 || !bytes.Equal(got, independent.code) {
		t.Fatal("relocated cells disagree with the independently sized symbolic program")
	}
	for i, want := range []uint32{
		independent.procedures["main"], independent.procedures["helper"], independent.checkpoints[0],
		20, uint32(len(independent.code)), 0, 0xfffffffc,
	} {
		if addresses[i] != want {
			t.Fatalf("address %d: got %#x, want %#x", i, addresses[i], want)
		}
	}

	for name, ref := range map[string]dryRunAddress{
		"at deleted instruction": {dryRunExecutable, 20},
		"inside deleted operand": {dryRunScopeEnd, 24},
		"past code end":          {dryRunScopeEnd, uint32(len(old.code)) + 4},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := dryRunRemoveConstantReload(old.code, 20, []dryRunAddress{ref}); err == nil {
				t.Fatal("projected an unsupported code reference")
			}
		})
	}
	t.Run("unsupported opcode", func(t *testing.T) {
		code := bytes.Clone(old.code)
		binary.LittleEndian.PutUint32(code[28:], 50) // CALL.PRI has no proven direct target.
		if out, refs, err := dryRunRemoveConstantReload(code, 20, nil); err == nil || out != nil || refs != nil {
			t.Fatal("returned a partial layout for an unsupported instruction")
		}
	})
	t.Run("different constant", func(t *testing.T) {
		code := bytes.Clone(old.code)
		binary.LittleEndian.PutUint32(code[24:], 8)
		if _, _, err := dryRunRemoveConstantReload(code, 20, nil); err == nil {
			t.Fatal("removed a constant with a different value")
		}
	})
	t.Run("incoming branch", func(t *testing.T) {
		code := bytes.Clone(old.code)
		binary.LittleEndian.PutUint32(code[44:], 20) // JZER operand targets the removed instruction.
		if _, _, err := dryRunRemoveConstantReload(code, 20, nil); err == nil {
			t.Fatal("rewrote a target on the edited instruction")
		}
	})
}
