package compat

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type fallthroughJump struct {
	label  string
	target uint32
}

// stagedFallthroughJumps looks for an unconditional symbolic jump followed
// immediately by its own label (possibly among aliases). This is an
// opportunity census, not a proof that a removal preserves every entry,
// target, debug record, or alignment requirement.
func stagedFallthroughJumps(assembly []byte) ([]fallthroughJump, error) {
	lines := liftStagedProbe(assembly)
	var candidates []fallthroughJump
	pending := ""
	for _, line := range lines {
		if line.procedure == 0 {
			pending = ""
			continue
		}
		if line.opcode == "jump" {
			pending = line.operand
			continue
		}
		if pending != "" && line.label != "" {
			if pending == line.label {
				_, comment, _ := strings.Cut(string(line.raw), ";")
				target, err := strconv.ParseUint(strings.TrimSpace(comment), 16, 32)
				if err != nil {
					return nil, fmt.Errorf("missing staged code offset for jump to label %s", pending)
				}
				candidates = append(candidates, fallthroughJump{label: pending, target: uint32(target)})
				pending = ""
			}
			continue
		}
		source, _, _ := strings.Cut(string(line.raw), ";")
		if strings.TrimSpace(source) != "" {
			pending = "" // Includes instructions, case rows, and checkpoints.
		}
	}
	return candidates, nil
}

func TestStagedFallthroughProbe(t *testing.T) {
	assembly := "CODE\nproc\njump 0a\n; comment only\nl.0b ; 0010\nl.a ; 0010\n" +
		"jump 0c\nbreak\nl.c ; 001c\n" +
		"jump 0d\ncase 0 0d\nl.d ; 002c\n" +
		"jump 0e\nproc\nl.e ; 003c\n" +
		"jzer ff\nl.ff ; 004c\n" +
		"jump 0f\nDATA\nl.f ; 005c\n"
	got, err := stagedFallthroughJumps([]byte(assembly))
	if err != nil || len(got) != 1 || got[0] != (fallthroughJump{"a", 16}) {
		t.Fatalf("got %+v (%v), want only jump to its following aliased label", got, err)
	}
	if _, err := stagedFallthroughJumps([]byte("CODE\nproc\njump a\nl.a\n")); err == nil {
		t.Fatal("candidate without compiler-reported offset was accepted")
	}
}

func requireEncodedFallthrough(t *testing.T, image []byte, candidates []fallthroughJump) {
	t.Helper()
	read := binary.LittleEndian.Uint32
	if len(image) < 56 || binary.LittleEndian.Uint16(image[8:])&4 != 0 {
		t.Fatal("measurement requires a complete noncompact AMX image")
	}
	start, end := uint64(read(image[12:])), uint64(read(image[16:]))
	if start < 56 || start >= end || end > uint64(len(image)) {
		t.Fatal("invalid AMX code range")
	}
	code := image[start:end]
	for _, candidate := range candidates {
		dst := uint64(candidate.target)
		if dst < 8 || dst%4 != 0 || dst+4 > uint64(len(code)) {
			t.Fatalf("label %s outside code: %d", candidate.label, dst)
		}
		if op, operand := read(code[dst-8:]), read(code[dst-4:]); op != 51 || operand != candidate.target {
			t.Fatalf("label %s: staged candidate not encoded as JMP to next cell pair (opcode=%d, operand=%d, target=%d)", candidate.label, op, operand, dst)
		}
	}
}

func TestStagedFallthroughSurvey(t *testing.T) {
	compiler := buildCompiler(t)
	const probe = `public jump_probe(value) {
    goto next;
next:
    return value + 7;
}

public distant_probe(value) {
    if (value) goto finish;
    value += 1;
finish:
    return value;
}
`
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "goto.sma"), probe)
	check := func(t *testing.T, executable, file, mode string, want int, extra ...string) {
		t.Helper()
		args := append([]string{file, mode, "-C-", "-oresult"}, extra...)
		assembled := runCompiler(t, executable, dir, append(append([]string(nil), args...), "-a"))
		if assembled.exit > 1 || len(assembled.files["result.asm"]) == 0 {
			t.Fatalf("staging failed: exit %d: %s", assembled.exit, assembled.stdout)
		}
		candidates, err := stagedFallthroughJumps(assembled.files["result.asm"])
		if err != nil {
			t.Fatal(err)
		}
		result := runCompiler(t, executable, dir, args)
		if result.exit > 1 || len(result.files["result.amxx"]) == 0 {
			t.Fatalf("assembly failed: exit %d: %s", result.exit, result.stdout)
		}
		_, image := decodePlugin(t, result.files["result.amxx"])
		requireEncodedFallthrough(t, image, candidates)
		if file == "goto.sma" && mode == "-d3" {
			read := binary.LittleEndian.Uint32
			code := image[read(image[12:]):read(image[16:])]
			found := false
			for _, line := range liftStagedProbe(assembled.files["result.asm"]) {
				if line.label != "0" {
					continue
				}
				_, comment, _ := strings.Cut(string(line.raw), ";")
				dst, err := strconv.ParseUint(strings.TrimSpace(comment), 16, 32)
				if err != nil || dst < 12 || dst+4 > uint64(len(code)) ||
					read(code[dst-12:]) != 51 || read(code[dst-8:]) != uint32(dst) || read(code[dst-4:]) != 137 {
					t.Fatalf("the direct goto should skip an encoded BREAK before target %q", line.raw)
				}
				t.Log("the deliberate goto skips a BREAK under -d3")
				found = true
				break
			}
			if !found {
				t.Fatal("missing staged label for the deliberate goto")
			}
		}
		t.Logf("%d direct JMPs to the following logical instruction", len(candidates))
		if len(candidates) != want {
			t.Fatalf("found %d fallthrough jumps, want %d", len(candidates), want)
		}
	}
	workloads := absolute(t, "testdata/benchmark/workloads.sma")
	for _, mode := range []string{"-d0", "-d3"} {
		want := 0
		if mode == "-d0" {
			want = 1
		}
		t.Run("goto/"+mode, func(t *testing.T) { check(t, compiler, "goto.sma", mode, want) })
		t.Run("workloads/"+mode, func(t *testing.T) { check(t, compiler, workloads, mode, 0) })
		if reference := os.Getenv("AMXX_REFERENCE"); reference != "" {
			t.Run("legacy-goto/"+mode, func(t *testing.T) {
				check(t, absolute(t, reference), "goto.sma", mode, want)
			})
		}
	}
	t.Run("stock", func(t *testing.T) {
		upstream := os.Getenv("AMXX_UPSTREAM")
		if upstream == "" {
			t.Skip("requires pinned AMX Mod X 1.10 checkout")
		}
		plugins := filepath.Join(absolute(t, upstream), "plugins")
		for _, mode := range []string{"-d0", "-d3"} {
			for _, name := range []string{"admincmd.sma", "adminvote.sma", "mapchooser.sma", "timeleft.sma"} {
				t.Run(name+"/"+mode, func(t *testing.T) {
					check(t, compiler, filepath.Join(plugins, name), mode, 0, "-i"+filepath.Join(plugins, "include"))
				})
			}
		}
	})
}
