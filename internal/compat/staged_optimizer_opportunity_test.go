package compat

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The probe consumes trusted staged output from the benchmark, not an
// arbitrary binary or a production optimization path.
type stagedLine struct {
	raw       []byte
	opcode    string
	operand   string
	label     string
	procedure int
}

// liftStagedProbe preserves every byte, including comments and line endings.
// An unclassified line remains a boundary; the probe never skips across it.
func liftStagedProbe(assembly []byte) []stagedLine {
	var lines []stagedLine
	code, procedure, nextProcedure := false, 0, 0
	for len(assembly) != 0 {
		end := bytes.IndexByte(assembly, '\n') + 1
		if end == 0 {
			end = len(assembly)
		}
		raw := assembly[:end]
		assembly = assembly[end:]
		line := stagedLine{raw: raw}
		instruction, _, _ := strings.Cut(string(raw), ";")
		words := strings.Fields(instruction)
		switch {
		case len(words) == 1 && words[0] == "CODE":
			code, procedure = true, 0
		case len(words) > 0 && (words[0] == "DATA" || words[0] == "STKSIZE"):
			code, procedure = false, 0
		case code && len(words) == 1 && words[0] == "proc":
			nextProcedure++
			procedure = nextProcedure
		case procedure != 0 && len(words) == 1 && strings.HasPrefix(words[0], "l."):
			if value, err := strconv.ParseUint(words[0][2:], 16, 32); err == nil {
				line.label = strconv.FormatUint(value, 16)
			}
		case len(words) == 1 && words[0] == "retn":
			line.opcode = words[0]
		case len(words) == 2 && words[0] == "jump":
			if value, err := strconv.ParseUint(words[1], 16, 32); err == nil {
				line.opcode, line.operand = words[0], strconv.FormatUint(value, 16)
			}
		}
		line.procedure = procedure
		lines = append(lines, line)
	}
	return lines
}

func postReturnJumpCandidates(lines []stagedLine) int {
	type labelSite struct{ count, procedure int }
	labels := map[string]labelSite{}
	for _, line := range lines {
		if line.label != "" {
			previous := labels[line.label]
			labels[line.label] = labelSite{previous.count + 1, line.procedure}
		}
	}
	count := 0
	for i := 1; i < len(lines); i++ {
		prev, here := lines[i-1], lines[i]
		target := labels[here.operand]
		if prev.opcode == "retn" && here.opcode == "jump" && here.procedure != 0 &&
			prev.procedure == here.procedure && target.count == 1 && target.procedure == here.procedure {
			count++
		}
	}
	return count
}

func TestStagedOptimizerOpportunity(t *testing.T) {
	compiler := buildCompiler(t)
	source, err := os.ReadFile("testdata/benchmark/workloads.sma")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"-d0", "-d1", "-d2", "-d3"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "workloads.sma"), string(source))
			r := runCompiler(t, compiler, dir, []string{"workloads.sma", mode, "-a", "-oresult"})
			assembly := r.files["result.asm"]
			if r.exit != 0 || len(assembly) == 0 {
				t.Fatalf("assembly exit %d: %s", r.exit, r.stdout)
			}
			lines := liftStagedProbe(assembly)
			var lowered []byte
			for _, line := range lines {
				lowered = append(lowered, line.raw...)
			}
			if !bytes.Equal(assembly, lowered) {
				t.Fatal("no-op lift/lower changed staged bytes")
			}
			if got := postReturnJumpCandidates(lines); got != 4 {
				t.Fatalf("got %d unlabeled post-RETN jumps; want 4 in benchmark switch", got)
			}
			if mode == "-d0" {
				requireAssembledSwitchTargets(t, compiler, dir, lines)
			}

		})
	}
}

func TestPostReturnJumpProbeAbstainsAtBoundaries(t *testing.T) {
	for name, source := range map[string]string{
		"incoming label":           "\tretn\r\nl.b\r\n\tjump a\r\nl.a",
		"debug checkpoint":         "\tretn\n\tbreak\t; line 2\n\tjump a\nl.a\n",
		"comment boundary":         "\tretn\n\t;\u0024exp\n\tjump a\nl.a\n",
		"missing label":            "\tretn\n\tjump b\nl.a\n",
		"duplicate label":          "\tretn\n\tjump a\nl.a\nl.a\n",
		"unsupported operand":      "\tretn\n\tjump something\nl.a\n",
		"same numeric label twice": "\tretn\n\tjump a\nl.a\nl.0A\n",
		"cross-procedure target":   "\tretn\n\tjump a\n\tproc\nl.a\n",
		"data-section target":      "\tretn\n\tjump a\nDATA\nl.a\n",
		"non-return opcode":        "\tzero.pri\n\tjump a\nl.a\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := postReturnJumpCandidates(liftStagedProbe([]byte("CODE\n\tproc\n" + source))); got != 0 {
				t.Fatalf("classified %d candidates in %q", got, source)
			}
		})
	}
}

// The benchmark switch has four branches emitted as label, CONST.PRI, RETN,
// JUMP. Tie the staged labels and symbolic jump operands to decoded, uncompact
// code. This observes the legacy layout; it does not rewrite it or prove the
// absence of other relocations in arbitrary Pawn.
func requireAssembledSwitchTargets(t *testing.T, compiler, dir string, lines []stagedLine) {
	t.Helper()
	r := runCompiler(t, compiler, dir, []string{"workloads.sma", "-d0", "-C-", "-oresult"})
	if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
		t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
	}
	_, image := decodePlugin(t, r.files["result.amxx"])
	if len(image) < 56 {
		t.Fatal("missing AMX header")
	}
	read := binary.LittleEndian.Uint32
	cod, dat := int(read(image[12:])), int(read(image[16:]))
	if cod < 56 || dat < cod || dat > len(image) {
		t.Fatal("invalid code bounds")
	}
	code := image[cod:dat]
	labelOffsets := make(map[string]int)
	for _, line := range lines {
		if line.label == "" {
			continue
		}
		_, comment, ok := strings.Cut(string(line.raw), ";")
		if !ok {
			continue
		}
		raw, err := strconv.ParseUint(strings.TrimSpace(comment), 16, 31)
		if err == nil {
			labelOffsets[line.label] = int(raw)
		}
	}
	const retnOpcode, jumpOpcode = 48, 51 // stock 32-bit AMX opcodes
	count := 0
	for i := 3; i < len(lines); i++ {
		anchor, value, ret, jmp := lines[i-3], lines[i-2], lines[i-1], lines[i]
		if anchor.label == "" || ret.opcode != "retn" || jmp.opcode != "jump" {
			continue
		}
		op, _, _ := strings.Cut(string(value.raw), ";")
		args := strings.Fields(op)
		if len(args) != 2 || args[0] != "const.pri" {
			continue
		}
		start, startOK := labelOffsets[anchor.label]
		dest, destOK := labelOffsets[jmp.operand]
		if !startOK || !destOK || start%4 != 0 || start+20 > len(code) || dest%4 != 0 || dest >= len(code) {
			t.Fatalf("unproven switch layout: source %q at %d, target %q at %d", anchor.label, start, jmp.operand, dest)
		}
		if read(code[start+8:]) != retnOpcode || read(code[start+12:]) != jumpOpcode || read(code[start+16:]) != uint32(dest) {
			t.Fatalf("assembled return/jump at %d does not reference staged target %d", start, dest)
		}
		count++
	}
	if count != 4 {
		t.Fatalf("checked %d of 4 compiled switch targets", count)
	}
}
