package compat

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestStagedReloadRequiresFrontendProvenance(t *testing.T) {
	const source = "vm_optimizer_source_origin.sma"
	const header = "vm_optimizer_raw_reload.inc"
	dir, compiler := t.TempDir(), buildCompiler(t)
	for _, name := range []string{source, header} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, name), string(data))
	}
	const constPri, checkpoint = 11, 137
	for _, mode := range []string{"-d0", "-d1", "-d2", "-d3"} {
		t.Run(mode, func(t *testing.T) {
			var layouts [2]stagedOrdinaryLayout
			for i := range layouts {
				args := []string{source, mode, "-a", "-oresult"}
				if i != 0 {
					args = append(args, "ADD_RELOAD=1")
				}
				r := runCompiler(t, compiler, dir, args)
				if r.exit != 0 || len(r.files["result.asm"]) == 0 {
					t.Fatalf("assembly exit %d: %s", r.exit, r.stdout)
				}
				layout, err := reconstructStagedOrdinaryLayout(r.files["result.asm"])
				if err != nil {
					t.Fatal(err)
				}
				layouts[i] = layout
				args[2] = "-C-"
				r = runCompiler(t, compiler, dir, args)
				if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
					t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
				}
				_, image := decodePlugin(t, r.files["result.amxx"])
				requireStagedOrdinaryLayout(t, image, layout, []string{"optimizer_source_origin"})
			}
			plain, raw := layouts[0].code, layouts[1].code
			instruction := binary.LittleEndian.AppendUint32(nil, constPri)
			instruction = binary.LittleEndian.AppendUint32(instruction, 7)
			if len(raw)-len(plain) != len(instruction) ||
				bytes.Count(plain, instruction) != 1 || bytes.Count(raw, instruction) != 2 {
				t.Fatal("expected precisely one extra literal reload from the enabled include")
			}
			want := bytes.Clone(instruction)
			if mode != "-d0" {
				want = binary.LittleEndian.AppendUint32(want, checkpoint)
			}
			want = append(want, instruction...)
			if !bytes.Contains(raw, want) {
				t.Fatal("expected raw and ordinary reloads in the same logical branch, with a checkpoint in debug modes")
			}
		})
	}
}
