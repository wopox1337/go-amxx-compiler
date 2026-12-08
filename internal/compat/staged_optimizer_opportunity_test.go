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
			requireAssembledSwitchTargets(t, compiler, dir, mode, lines)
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

// The benchmark switch has four branches emitted as label, optional BREAK,
// CONST.PRI, RETN, JUMP. Tie the staged labels and symbolic jump operands to
// logical code in each debug mode. Observe, never rewrite, layout.
func requireAssembledSwitchTargets(t *testing.T, compiler, dir, mode string, lines []stagedLine) {
	t.Helper()
	r := runCompiler(t, compiler, dir, []string{"workloads.sma", mode, "-C-", "-oresult"})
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
	requireCompactStagedParity(t, compiler, dir, mode, image)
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
	const constPri, retn, jump, checkpoint = 11, 48, 51, 137
	type switchArm struct {
		labelAt, address int
		value            uint32
	}
	var arms []switchArm
	for i := 3; i < len(lines); i++ {
		value, ret, jmp := lines[i-2], lines[i-1], lines[i]
		if ret.opcode != "retn" || jmp.opcode != "jump" {
			continue
		}
		op, _, _ := strings.Cut(string(value.raw), ";")
		args := strings.Fields(op)
		if len(args) != 2 || args[0] != "const.pri" {
			continue
		}
		anchorAt, delta := i-3, 0
		maybeBreak, _, _ := strings.Cut(string(lines[anchorAt].raw), ";")
		if strings.TrimSpace(maybeBreak) == "break" && anchorAt > 0 {
			anchorAt--
			delta = 4
		}
		anchor := lines[anchorAt]
		if anchor.label == "" {
			continue
		}
		start, startOK := labelOffsets[anchor.label]
		dest, destOK := labelOffsets[jmp.operand]
		constant, err := strconv.ParseUint(args[1], 16, 32)
		if !startOK || !destOK || err != nil || start%4 != 0 ||
			start+delta+20 > len(code) || dest%4 != 0 || dest >= len(code) {
			t.Fatalf("unproven switch layout: source %q at %d, target %q at %d", anchor.label, start, jmp.operand, dest)
		}
		if delta == 4 && read(code[start:]) != checkpoint {
			t.Fatalf("missing assembled checkpoint at switch case code+%d", start)
		}
		arms = append(arms, switchArm{anchorAt, start, uint32(constant)})
		start += delta
		if read(code[start:]) != constPri || read(code[start+4:]) != uint32(constant) ||
			read(code[start+8:]) != retn || read(code[start+12:]) != jump || read(code[start+16:]) != uint32(dest) {
			t.Fatalf("assembled case at %d disagrees with staged value %d and target %d", start, constant, dest)
		}
	}
	if len(arms) != 4 {
		t.Fatalf("checked %d of 4 compiled switch targets", len(arms))
	}

	// The branch value sequence in this trusted fixture is case 0, 1, 2,
	// followed by default. Verify entry to the case table and that its
	// logical-code addresses land at the start of the checked arms.
	first := arms[0]
	if first.labelAt == 0 || first.address < 8 {
		t.Fatal("missing staged dispatch before first switch arm")
	}
	dispatch, _, _ := strings.Cut(string(lines[first.labelAt-1].raw), ";")
	fields := strings.Fields(dispatch)
	if len(fields) != 2 || fields[0] != "switch" {
		t.Fatalf("unexpected instruction before first switch arm: %q", dispatch)
	}
	label, err := strconv.ParseUint(fields[1], 16, 32)
	if err != nil {
		t.Fatalf("invalid case table label: %q", fields[1])
	}
	table, ok := labelOffsets[strconv.FormatUint(label, 16)]
	const switchOpcode, caseTableOpcode = 129, 130
	// CASETBL, number of explicit cases, default, then key/target pairs.
	if !ok || table%4 != 0 || table > len(code)-(3+2*3)*4 ||
		read(code[first.address-8:]) != switchOpcode || read(code[first.address-4:]) != uint32(table) ||
		read(code[table:]) != caseTableOpcode || read(code[table+4:]) != 3 {
		t.Fatalf("unproven assembled switch dispatch at code+%d, table code+%d", first.address-8, table)
	}
	if arms[3].value != 23 || read(code[table+8:]) != uint32(arms[3].address) {
		t.Fatalf("switch default did not target the return-23 arm at code+%d", arms[3].address)
	}
	for key, result := range []uint32{7, 13, 17} {
		at := table + 12 + key*8
		arm := arms[key]
		if read(code[at:]) != uint32(key) || read(code[at+4:]) != uint32(arm.address) || arm.value != result {
			t.Fatalf("switch key %d did not target the return-%d arm at code+%d", key, result, arm.address)
		}
	}
	if mode == "-d2" || mode == "-d3" {
		requireStagedPublicEntries(t, image, code, lines)
	}
}

// The first checkpoint after each PROC gives an independent staged address.
// Verify public entry points before and after the switch in the actual image.
func requireStagedPublicEntries(t *testing.T, image, code []byte, lines []stagedLine) {
	t.Helper()
	read := binary.LittleEndian.Uint32
	entries := make(map[string]uint32)
	for i := 1; i < len(lines); i++ {
		op, name, ok := strings.Cut(string(lines[i-1].raw), ";")
		next, offset, nextOK := strings.Cut(string(lines[i].raw), ";")
		if !ok || !nextOK || strings.TrimSpace(op) != "proc" || strings.TrimSpace(next) != "break" {
			continue
		}
		at, err := strconv.ParseUint(strings.TrimSpace(offset), 16, 31)
		if err != nil || at < 4 {
			t.Fatalf("invalid staged entry checkpoint for %q: %q", name, offset)
		}
		entries[strings.TrimSpace(name)] = uint32(at) - 4
	}
	first, end := int(read(image[32:])), int(read(image[36:]))
	width := int(binary.LittleEndian.Uint16(image[10:]))
	codeStart := int(read(image[12:]))
	if first < 56 || end < first || end > codeStart || width != 8 || end-first != 3*width {
		t.Fatalf("invalid benchmark public table range %d..%d, width %d", first, end, width)
	}
	needed := map[string]bool{"loop_mix": true, "array_switch": true, "call_stack": true}
	for i := first; i < end; i += width {
		nameAt := int(read(image[i+4:]))
		if nameAt < end || nameAt >= codeStart {
			t.Fatalf("invalid benchmark public name offset %d", nameAt)
		}
		name, _, ok := strings.Cut(string(image[nameAt:codeStart]), "\x00")
		if !ok {
			t.Fatal("unterminated public name")
		}
		want, seen := entries[name]
		actual := read(image[i:])
		const proc, checkpoint = 46, 137
		if !needed[name] || !seen || actual != want || actual%4 != 0 || uint64(actual)+8 > uint64(len(code)) ||
			read(code[actual:]) != proc || read(code[actual+4:]) != checkpoint {
			t.Fatalf("public %q enters code+%d, staged entry code+%d (known=%v)", name, actual, want, seen)
		}
		delete(needed, name)
	}
	if len(needed) != 0 {
		t.Fatalf("missing staged public entries: %v", needed)
	}
}

// A packed byte index is not a code address: the VM uses expanded cell
// offsets. Compare compact builds against the same known uncompact fixture
// before using the addresses proven by the staged switch checks.
func requireCompactStagedParity(t *testing.T, compiler, dir, mode string, plain []byte) {
	t.Helper()
	r := runCompiler(t, compiler, dir, []string{"workloads.sma", mode, "-C+", "-oresult"})
	if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
		t.Fatalf("compact compile exit %d: %s", r.exit, r.stdout)
	}
	_, packed := decodePlugin(t, r.files["result.amxx"])
	read := binary.LittleEndian.Uint32
	flags := binary.LittleEndian.Uint16
	const compactFlag = 4
	if len(packed) < 56 || flags(packed[8:])&compactFlag == 0 || flags(plain[8:])&compactFlag != 0 ||
		flags(packed[8:])&^compactFlag != flags(plain[8:]) {
		t.Fatal("expected matched compact and uncompact AMX formats")
	}
	cod, hea, plainEnd := int(read(plain[12:])), int(read(plain[20:])), int(read(plain))
	packedEnd := int(read(packed))
	if cod < 56 || hea < cod || hea != plainEnd || plainEnd > len(plain) ||
		packedEnd <= cod || packedEnd >= plainEnd || packedEnd > len(packed) ||
		!bytes.Equal(plain[10:cod], packed[10:cod]) {
		t.Fatal("compact image changed logical offsets or symbol tables, or did not compress the benchmark")
	}
	if expanded := expandStagedFixtureCells(t, packed[cod:packedEnd], hea-cod); !bytes.Equal(expanded, plain[cod:hea]) {
		t.Fatal("compact build changed logical code or initialized data")
	}
	if mode == "-d2" || mode == "-d3" {
		// Debug offsets are logical; compare the records, not their
		// physical position or trailing AMXX wrapper bytes.
		if !bytes.Equal(plain[plainEnd:debugEnd(t, plain)], packed[packedEnd:debugEnd(t, packed)]) {
			t.Fatal("compact build changed logical debug records")
		}
	}
}

// Test-only reader for the exact 32-bit compiler-produced fixture. AMX's
// signed seven-bit groups are most significant first; the high bit marks a
// continuation and the first group's 0x40 bit supplies the sign. See the
// pinned AMX Mod X interpreter's expand() in amxmodx/amx.cpp.
func expandStagedFixtureCells(t *testing.T, stream []byte, expectedBytes int) []byte {
	t.Helper()
	if expectedBytes < 0 || expectedBytes%4 != 0 {
		t.Fatal("invalid expected logical AMX cell range")
	}
	dst := make([]byte, 0, expectedBytes)
	for len(stream) != 0 {
		var val int64
		negative := stream[0]&0x40 != 0
		groups := 0
		for {
			if groups == 5 || len(stream) == 0 {
				t.Fatal("invalid compact 32-bit cell")
			}
			b := stream[0]
			stream = stream[1:]
			groups++
			val = val<<7 | int64(b&0x7f)
			if b&0x80 == 0 {
				break
			}
		}
		if negative {
			val -= 1 << (7 * groups)
		}
		if int64(int32(val)) != val || len(dst) == expectedBytes {
			t.Fatal("compact cells exceed the expected 32-bit layout")
		}
		dst = binary.LittleEndian.AppendUint32(dst, uint32(val))
	}
	if len(dst) != expectedBytes {
		t.Fatalf("expanded %d bytes, expected %d", len(dst), expectedBytes)
	}
	return dst
}
