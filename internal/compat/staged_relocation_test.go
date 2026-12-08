package compat

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Fixture-only subset of the pinned AMXX VM opcode table. An unknown form
// stops the reconstruction, rather than assuming one cell or skipping it.
var stagedRelocationOps = map[string]struct {
	code uint32
	args int
}{
	"load.pri": {1, 1}, "load.s.pri": {3, 1}, "load.s.alt": {4, 1},
	"const.pri": {11, 1}, "const.alt": {12, 1}, "addr.pri": {13, 1}, "stor.pri": {15, 1}, "stor.s.pri": {17, 1},
	"move.alt": {34, 0}, "push.pri": {36, 0}, "push.c": {39, 1},
	"push.s": {41, 1}, "pop.alt": {43, 0}, "stack": {44, 1}, "proc": {46, 0}, "retn": {48, 0},
	"call": {49, 1}, "jump": {51, 1}, "jzer": {53, 1},
	"smul": {72, 0}, "add": {78, 0}, "add.c": {87, 1}, "smul.c": {88, 1},
	"zero.pri": {89, 0}, "zero.alt": {90, 0}, "inc.s": {110, 1},
	"dec.s": {115, 1}, "halt": {120, 1}, "sysreq.c": {123, 1}, "pushaddr": {133, 1}, "break": {137, 0},
}

var stagedOrdinaryName = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)

type stagedOrdinaryLayout struct {
	code              []byte
	procedures        map[string]uint32
	checkpoints       []uint32
	calls, branches   int
	backward, forward bool
}

// Reconstruct logical code by sizing instructions and resolving labels. Code,
// label and BREAK offset comments are deliberately not address inputs. The
// parser only knows trusted fixtures; staged text alone does not prove that an
// otherwise supported opcode was not hand-emitted with #emit.
func reconstructStagedOrdinaryLayout(assembly []byte) (stagedOrdinaryLayout, error) {
	type relocation struct {
		operand, source int
		target          string
		procedure       string
		call            bool
	}
	type label struct {
		cell      int
		procedure string
	}
	parseHex := func(raw string) (uint32, error) {
		v, err := strconv.ParseUint(raw, 16, 32)
		return uint32(v), err
	}
	var cells []uint32
	var pending []relocation
	layout := stagedOrdinaryLayout{procedures: map[string]uint32{}}
	labels := map[uint32]label{}
	executable := map[int]string{}
	inCode, inData := false, false
	procedure := ""
	for i, raw := range strings.Split(string(assembly), "\n") {
		opText, annotation, _ := strings.Cut(raw, ";")
		parts := strings.Fields(opText)
		if len(parts) == 0 {
			continue
		}
		op := parts[0]
		switch {
		case op == "CODE" && len(parts) == 1:
			inCode, inData = true, false
			procedure = ""
			continue
		case op == "DATA" && len(parts) == 1:
			inCode, inData = false, true
			continue
		case op == "STKSIZE" && len(parts) == 2:
			inCode, inData = false, false
			continue
		case inData && op == "dump":
			continue
		case inCode && strings.HasPrefix(op, "l.") && len(parts) == 1:
			id, err := parseHex(op[2:])
			_, duplicate := labels[id]
			if err != nil || duplicate || procedure == "" {
				return stagedOrdinaryLayout{}, fmt.Errorf("line %d: unsupported label %q", i+1, op)
			}
			labels[id] = label{len(cells), procedure}
			continue
		}
		spec, supported := stagedRelocationOps[op]
		if !inCode || !supported || len(parts) != spec.args+1 {
			return stagedOrdinaryLayout{}, fmt.Errorf("line %d: unsupported instruction %q", i+1, opText)
		}
		if op == "proc" {
			procedure = strings.TrimSpace(annotation)
			_, duplicate := layout.procedures[procedure]
			if !stagedOrdinaryName.MatchString(procedure) || duplicate {
				return stagedOrdinaryLayout{}, fmt.Errorf("line %d: unsupported procedure %q", i+1, procedure)
			}
			layout.procedures[procedure] = uint32(len(cells) * 4)
		}
		at := len(cells)
		executable[at] = op
		if op == "break" {
			layout.checkpoints = append(layout.checkpoints, uint32(at*4))
		}
		cells = append(cells, spec.code)
		if spec.args == 0 {
			continue
		}
		switch op {
		case "call", "jump", "jzer":
			pending = append(pending, relocation{len(cells), at, parts[1], procedure, op == "call"})
			cells = append(cells, 0)
		default:
			v, err := parseHex(parts[1])
			if err != nil {
				return stagedOrdinaryLayout{}, fmt.Errorf("line %d: unsupported operand %q", i+1, parts[1])
			}
			cells = append(cells, v)
		}
	}
	for _, fix := range pending {
		if fix.call {
			at, exists := layout.procedures[fix.target]
			if !exists {
				return stagedOrdinaryLayout{}, fmt.Errorf("unknown procedure %q", fix.target)
			}
			cells[fix.operand] = at
			layout.calls++
			continue
		}
		id, err := parseHex(fix.target)
		target, exists := labels[id]
		op, atInstruction := executable[target.cell]
		if err != nil || !exists || !atInstruction || op == "proc" || fix.procedure != target.procedure {
			return stagedOrdinaryLayout{}, fmt.Errorf("unproven local branch %q in %q", fix.target, fix.procedure)
		}
		cells[fix.operand] = uint32(target.cell * 4)
		layout.branches++
		layout.backward = layout.backward || target.cell < fix.source
		layout.forward = layout.forward || target.cell > fix.source
	}
	layout.code = make([]byte, len(cells)*4)
	for i, v := range cells {
		binary.LittleEndian.PutUint32(layout.code[i*4:], v)
	}
	return layout, nil
}

func TestStagedOrdinaryRelocations(t *testing.T) {
	effects, err := os.ReadFile("testdata/vm_optimizer_effects.sma")
	if err != nil {
		t.Fatal(err)
	}
	const loop = `stock step(value) {
	return value + 2;
}
public accumulate(count) {
	new result;
	while (count) {
		result = step(result);
		count--;
	}
	return result;
}
public another(value) {
	return step(value);
}
main() {
	return step(0);
}
`
	compiler := buildCompiler(t)
	for _, fixture := range []struct {
		name, code string
		public     []string
		calls      int
		backward   bool
	}{
		{"effects", string(effects), []string{"optimizer_effects"}, 1, false},
		{"loop", loop, []string{"accumulate", "another"}, 3, true},
	} {
		for _, mode := range []string{"-d0", "-d1", "-d2", "-d3"} {
			t.Run(fixture.name+"/"+mode, func(t *testing.T) {
				dir := t.TempDir()
				writeFile(t, filepath.Join(dir, "fixture.sma"), fixture.code)
				r := runCompiler(t, compiler, dir, []string{"fixture.sma", mode, "-a", "-oresult"})
				if r.exit != 0 || len(r.files["result.asm"]) == 0 {
					t.Fatalf("assembly exit %d: %s", r.exit, r.stdout)
				}
				expected, err := reconstructStagedOrdinaryLayout(r.files["result.asm"])
				if err != nil {
					t.Fatal(err)
				}
				if expected.calls != fixture.calls || expected.branches < 2 ||
					expected.backward != fixture.backward || !expected.forward {
					t.Fatalf("unexpected coverage: %d calls, %d branches, forward %v, backward %v",
						expected.calls, expected.branches, expected.forward, expected.backward)
				}
				r = runCompiler(t, compiler, dir, []string{"fixture.sma", mode, "-C-", "-oresult"})
				if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
					t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
				}
				_, image := decodePlugin(t, r.files["result.amxx"])
				requireStagedOrdinaryLayout(t, image, expected, fixture.public)
				if fixture.name == "effects" && (mode == "-d2" || mode == "-d3") {
					requireStagedEffectsDebug(t, image, expected)
					packed := runCompiler(t, compiler, dir, []string{"fixture.sma", mode, "-C+", "-oresult"})
					if packed.exit != 0 || len(packed.files["result.amxx"]) == 0 {
						t.Fatalf("compact compile exit %d: %s", packed.exit, packed.stdout)
					}
					_, compactImage := decodePlugin(t, packed.files["result.amxx"])
					if len(compactImage) < 56 || binary.LittleEndian.Uint16(compactImage[8:])&4 == 0 {
						t.Fatal("effect fixture did not compact")
					}
					requireStagedEffectsDebug(t, compactImage, expected)
				}
			})
		}
	}
}

func requireStagedOrdinaryLayout(t *testing.T, image []byte, expected stagedOrdinaryLayout, public []string) {
	t.Helper()
	if len(image) < 56 {
		t.Fatal("missing AMX header")
	}
	read := binary.LittleEndian.Uint32
	cod, dat := int(read(image[12:])), int(read(image[16:]))
	first, end := int(read(image[32:])), int(read(image[36:]))
	width := int(binary.LittleEndian.Uint16(image[10:]))
	if first < 56 || end < first || cod < end || dat < cod || dat > len(image) ||
		width != 8 || end-first != len(public)*width {
		t.Fatal("invalid AMX code or public table range")
	}
	entry := ^uint32(0) // The AMX header uses -1 when there is no main.
	if at, exists := expected.procedures["main"]; exists {
		entry = at
	}
	if at := read(image[28:]); at != entry {
		t.Fatalf("entry point %#x; reconstructed %#x", at, entry)
	}
	actual := image[cod:dat]
	if len(actual) != len(expected.code) {
		t.Fatalf("logical code size %d; expected %d", len(actual), len(expected.code))
	}
	for offset := 0; offset < len(actual); offset += 4 {
		if a, b := read(actual[offset:]), read(expected.code[offset:]); a != b {
			t.Fatalf("code+%#x: assembled %#x, reconstructed %#x", offset, a, b)
		}
	}
	for i, want := range public {
		row := first + i*width
		nameOffset := int(read(image[row+4:]))
		if nameOffset < end || nameOffset >= cod {
			t.Fatalf("public %q: invalid name offset %d", want, nameOffset)
		}
		name, _, terminated := bytes.Cut(image[nameOffset:cod], []byte{0})
		at, known := expected.procedures[want]
		if !terminated || string(name) != want || !known || read(image[row:]) != at {
			t.Fatalf("public %q: assembled %q at %#x, reconstructed at %#x", want, name, read(image[row:]), at)
		}
	}
}

func TestStagedOrdinaryLayoutRejectsUnknownTargets(t *testing.T) {
	for name, text := range map[string]string{
		"duplicate procedure": "proc ; sample\nproc ; sample",
		"indirect call":       "proc ; sample\ncall.pri",
		"unknown call":        "proc ; sample\ncall missing",
		"unknown branch":      "proc ; sample\njump 1",
		"duplicate local":     "proc ; sample\nl.1\nl.01",
		"cross procedure":     "proc ; sample\njump 1\nproc ; other\nl.1\nretn",
		"end label":           "proc ; sample\njump 1\nl.1",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := reconstructStagedOrdinaryLayout([]byte("CODE\n" + text)); err == nil {
				t.Fatal("reconstructed layout without a proven relocation")
			}
		})
	}
}
