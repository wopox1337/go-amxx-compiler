package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

type censusCell struct {
	bits  uint32
	known bool
}

type localConstantUse struct {
	opcode string
	offset int32
	bits   uint32
}

// stagedLocalConstantUses is a read-only census of a small straight-line
// model, not an optimizer or a claim that a staged instruction is reachable.
// It deliberately forgets all state at labels, checkpoints, calls,
// address-taking, indirect memory operations, and unmodelled instructions.
// It does not infer a frame offset from PUSH.C.
func stagedLocalConstantUses(assembly []byte) []localConstantUse {
	var pri, alt censusCell
	frame := map[int32]censusCell{}
	inCode, inProc := false, false
	clearState := func() { pri, alt = censusCell{}, censusCell{}; clear(frame) }
	var uses []localConstantUse
	cell := func(text string) censusCell {
		v, err := strconv.ParseUint(text, 16, 32)
		return censusCell{uint32(v), err == nil}
	}
	for _, line := range bytes.Split(assembly, []byte{'\n'}) {
		source, _, _ := strings.Cut(string(line), ";")
		fields := strings.Fields(source)
		if len(fields) == 0 {
			continue
		}
		op := fields[0]
		switch op {
		case "CODE":
			inCode, inProc = len(fields) == 1, false
			clearState()
		case "DATA", "STKSIZE":
			inCode, inProc = false, false
			clearState()
		case "proc":
			inProc = inCode && len(fields) == 1
			clearState()
		}
		if !inProc {
			continue
		}
		var operand censusCell
		if len(fields) == 2 {
			operand = cell(fields[1])
		}
		off := int32(operand.bits)
		validSlot := operand.known && off < 0 && off%4 == 0
		switch {
		case op == "const.pri" && len(fields) == 2 && operand.known:
			pri = operand
		case op == "const.alt" && len(fields) == 2 && operand.known:
			alt = operand
		case op == "zero.pri" && len(fields) == 1:
			pri = censusCell{known: true}
		case op == "zero.alt" && len(fields) == 1:
			alt = censusCell{known: true}
		case op == "move.pri" && len(fields) == 1:
			pri = alt
		case op == "move.alt" && len(fields) == 1:
			alt = pri
		case op == "xchg" && len(fields) == 1:
			pri, alt = alt, pri
		case op == "stor.s.pri" && len(fields) == 2 && validSlot:
			frame[off] = pri
		case op == "stor.s.alt" && len(fields) == 2 && validSlot:
			frame[off] = alt
		case op == "zero.s" && len(fields) == 2 && validSlot:
			frame[off] = censusCell{known: true}
		case (op == "load.s.pri" || op == "load.s.alt" || op == "push.s") && len(fields) == 2 && validSlot:
			value := frame[off]
			if value.known {
				uses = append(uses, localConstantUse{op, off, value.bits})
			}
			if op == "load.s.pri" {
				pri = value
			} else if op == "load.s.alt" {
				alt = value
			} else {
				clearState()
			}
		default:
			clearState()
		}
	}
	return uses
}

func TestStagedLocalConstantBoundaries(t *testing.T) {
	seed := "const.pri ffffffff\nstor.s.pri fffffffc\n"
	read := "load.s.alt fffffffc\n"
	for _, boundary := range []string{"l.1\n", "break\n", "call foo\n", "sysreq.c 0\n", "addr.pri fffffffc\n", "stor.i\n", "stack 4\n", "jzer 0\n", "unknown\n", "DATA\nproc\n", "proc\n"} {
		if got := stagedLocalConstantUses([]byte("CODE\nproc\n" + seed + boundary + read)); len(got) != 0 {
			t.Errorf("crossed %q: %+v", boundary, got)
		}
	}
	asm := "CODE\nproc\n" + seed + read + "move.pri\nstor.s.pri fffffff8\nzero.s fffffffc\npush.s fffffffc\nload.s.pri fffffff8\n"
	got := stagedLocalConstantUses([]byte(asm))
	if len(got) != 2 || got[0] != (localConstantUse{"load.s.alt", -4, ^uint32(0)}) || got[1] != (localConstantUse{"push.s", -4, 0}) {
		t.Fatalf("unexpected fixed-width values: %+v", got)
	}
	for _, shape := range []string{"stor.s.pri 4\nload.s.pri 4\n", "stor.s.pri ffffffff\nload.s.pri ffffffff\n", "stor.s.pri fffffffc gc\n" + read} {
		if got := stagedLocalConstantUses([]byte("CODE\nproc\nconst.pri 1\n" + shape)); len(got) != 0 {
			t.Errorf("accepted a non-local or malformed operand: %+v", got)
		}
	}
}

func TestStagedLocalConstantSurvey(t *testing.T) {
	workloads, err := os.ReadFile("../compat/testdata/benchmark/workloads.sma")
	if err != nil {
		t.Fatal(err)
	}
	const witness = `native observe(value);
public witness(flag) {
    new score = flag;
    score = 7;
    return score;
}

public boundary(flag) {
    new score = flag;
    score = 9;
    observe(score);
    return score;
}

stock touch(&score, flag) { score += flag; }

public alias(flag) {
    new score = flag;
    score = 11;
    touch(score, flag);
    return score;
}
`
	fixture := fstest.MapFS{"workloads.sma": {Data: workloads}, "witness.sma": {Data: []byte(witness)}}
	for _, mode := range []string{"-d0", "-d3"} {
		for _, name := range []string{"workloads.sma", "witness.sma"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				out := observeStagedOptimizer(t, fixture, name, mode)
				if name == "witness.sma" && mode == "-d0" {
					requireLocalConstantUses(t, out, []localConstantUse{{"load.s.pri", -4, 7}, {"push.s", -4, 9}})
				} else {
					requireLocalConstantUses(t, out, nil)
				}
			})
		}
	}
	t.Run("stock", func(t *testing.T) {
		root := os.Getenv("AMXX_UPSTREAM")
		if root == "" {
			t.Skip("requires pinned AMX Mod X 1.10 checkout")
		}
		stock := os.DirFS(filepath.Join(root, "plugins"))
		for _, mode := range []string{"-d0", "-d3"} {
			for _, name := range []string{"admincmd.sma", "adminvote.sma", "mapchooser.sma", "timeleft.sma"} {
				t.Run(name+"/"+mode, func(t *testing.T) {
					requireLocalConstantUses(t, observeStagedOptimizer(t, stock, name, mode), nil)
				})
			}
		}
	})
}

func requireLocalConstantUses(t *testing.T, out Output, want []localConstantUse) {
	t.Helper()
	got := stagedLocalConstantUses(out.Data)
	if !slices.Equal(got, want) || out.rawEmission != rawEmissionAbsent {
		t.Fatalf("local constant census changed: got %+v, want %+v, raw provenance %d", got, want, out.rawEmission)
	}
	t.Logf("%d stack-local constant reads: %+v; raw emission absent", len(got), got)
}
