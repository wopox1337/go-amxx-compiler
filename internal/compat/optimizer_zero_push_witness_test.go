package compat

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// The paired witness is written manually in the test fixture, never
// produced by a compiler pass. Compare the encoded regions as well as
// the staged change so the execution check cannot pass on identical input.
func TestZeroPushWitnessLayout(t *testing.T) {
	compiler := buildCompiler(t)
	root := t.TempDir()
	for _, name := range []string{"vm_zero_push_probe.sma", "vm_zero_push_before.inc", "vm_zero_push_after.inc"} {
		source, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, name), string(source))
	}
	cells := func(values ...uint32) []byte {
		data := make([]byte, 0, len(values)*4)
		for _, value := range values {
			data = binary.LittleEndian.AppendUint32(data, value)
		}
		return data
	}
	// The zero write to score and the independent overwrite of PRI survive
	// the pair. The popped argument goes to a different local.
	const score, argument = 0xfffffffc, 0xfffffff8
	before := cells(92, score, 3, score, 36, 3, 12, 43, 18, argument)
	after := cells(92, score, 39, 0, 3, 12, 43, 18, argument)
	for _, arch := range []struct {
		flag             string
		align, codeDelta int
	}{{"-A4", 4, 4}, {"-A16", 16, 0}} {
		t.Run(arch.flag, func(t *testing.T) {
			read := binary.LittleEndian.Uint32
			build := func(fold bool) []byte {
				args := []string{"vm_zero_push_probe.sma", "-d0", "-C-", arch.flag, "-oresult"}
				if fold {
					args = append(args, "USE_IMMEDIATE_PUSH=1")
				}
				r := runCompiler(t, compiler, root, args)
				if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
					t.Fatalf("witness build failed (fold=%t): %d %s", fold, r.exit, r.stdout)
				}
				_, image := decodePlugin(t, r.files["result.amxx"])
				if len(image) < 56 || binary.LittleEndian.Uint16(image[8:])&4 != 0 {
					t.Fatal("expected a plain 32-bit AMX image")
				}
				cod, dat := int(read(image[12:])), int(read(image[16:]))
				if cod < 56 || dat <= cod || dat > len(image) || (dat-cod)%arch.align != 0 {
					t.Fatal("invalid layout for requested alignment")
				}
				return image[cod:dat]
			}
			oldCode, newCode := build(false), build(true)
			for i, entry := range []struct{ code, expected, other []byte }{
				{oldCode, before, after}, {newCode, after, before},
			} {
				if at := bytes.Index(entry.code, entry.expected); at < 0 || at%4 != 0 ||
					bytes.Count(entry.code, entry.expected) != 1 || bytes.Contains(entry.code, entry.other) {
					t.Fatalf("witness %d does not encode the uniquely expected zero-push sequence", i)
				}
			}
			if got := len(oldCode) - len(newCode); got != arch.codeDelta {
				t.Fatalf("padded logical code delta = %d, want %d", got, arch.codeDelta)
			}
			t.Logf("zero-push witness padded logical code: %d → %d bytes", len(oldCode), len(newCode))
		})
	}
}
