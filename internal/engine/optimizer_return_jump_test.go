package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
)

func TestOptimizerReturnJumpBenchmark(t *testing.T) {
	source, err := os.ReadFile("../compat/testdata/benchmark/workloads.sma")
	if err != nil {
		t.Fatal(err)
	}
	compile := func(mode, compact string, code []byte) Output {
		t.Helper()
		open := func(_ context.Context, name string) (io.ReadCloser, int64, error) {
			if filepath.Base(strings.ReplaceAll(name, "\\", "/")) != "workloads.sma" {
				return nil, 0, os.ErrNotExist
			}
			return io.NopCloser(bytes.NewReader(code)), int64(len(code)), nil
		}
		args := []string{"amxxpc", "workloads.sma", mode, compact, "-oworkloads"}
		var log bytes.Buffer
		out, err := compileScheduled(t.Context(), args, &log, nil, DefaultLimits(), Reproducibility{}, open, true, compilePermits, true)
		if err != nil || out.Code > 1 || out.Kind != Image || len(out.Data) == 0 {
			t.Fatalf("compile %s %s: code=%d, error=%v, log=%s", mode, compact, out.Code, err, &log)
		}
		return out
	}
	plain := compile("-d0", "-C-", source)
	original := bytes.Clone(plain.Data)
	smaller, changed := pruneReturnJumps(plain.Data, plain.rawEmission)
	read := binary.LittleEndian.Uint32
	if !changed || len(original)-len(smaller) != 32 || read(original[16:])-read(smaller[16:]) != 32 {
		t.Fatalf("expected four jumps and 32 fewer logical bytes: changed=%v, image %d -> %d", changed, len(original), len(smaller))
	}
	if !bytes.Equal(plain.Data, original) || read(original[12:]) != read(smaller[12:]) ||
		read(original[24:])-read(original[16:]) != read(smaller[24:])-read(smaller[16:]) ||
		!bytes.Equal(original[read(original[16:]):], smaller[read(smaller[16:]):]) {
		t.Fatal("rewrite modified the input, data contents, or data/stack budget")
	}
	raw := bytes.Replace(source, []byte("    new value = 17;"), []byte("#emit const.pri 17\n    new value = 17;"), 1)
	for _, fixture := range []struct {
		name string
		out  Output
	}{
		{"unobserved", Output{Data: original}},
		{"compact", compile("-d0", "-C+", source)},
		{"checked", compile("-d1", "-C-", source)},
		{"debug", compile("-d2", "-C-", source)},
		{"raw emission", compile("-d0", "-C-", raw)},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			before := bytes.Clone(fixture.out.Data)
			if got, changed := pruneReturnJumps(fixture.out.Data, fixture.out.rawEmission); changed || !bytes.Equal(got, before) {
				t.Fatal("unsupported image did not fall back unchanged")
			}
		})
	}
	t.Run("incoming case reference", func(t *testing.T) {
		blocked := bytes.Clone(original)
		code := blocked[read(blocked[12:]):read(blocked[16:])]
		cells := func(a, b uint32) []byte {
			return binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, a), b)
		}
		candidate := bytes.Index(code, cells(pawnRetn, pawnJump)) + 4
		table := bytes.Index(code, cells(pawnCaseTable, 3))
		if candidate < 4 || candidate%4 != 0 || table < 0 || table%4 != 0 {
			t.Fatal("fixture no longer provides the expected jump and case table")
		}
		binary.LittleEndian.PutUint32(code[table+8:], uint32(candidate))
		if _, changed := pruneReturnJumps(blocked, rawEmissionAbsent); changed {
			t.Fatal("discarded an instruction with an incoming case-table reference")
		}
	})
	const dataSetup = "new limit = 4093;\n"
	const main = "\nmain() { return element_value(1); }\n"
	withData := append([]byte(dataSetup), bytes.ReplaceAll(source, []byte("% 4093"), []byte("% limit"))...)
	withData = append(withData, main...)
	dataImage := compile("-d0", "-C-", withData)
	dataReduced, changed := pruneReturnJumps(dataImage.Data, dataImage.rawEmission)
	if !changed || read(dataImage.Data[28:])-read(dataReduced[28:]) != 32 ||
		read(dataImage.Data[16:])-read(dataReduced[16:]) != 32 ||
		len(dataImage.Data)-int(read(dataImage.Data[16:])) != 4 ||
		!bytes.Equal(dataImage.Data[read(dataImage.Data[16:]):], dataReduced[read(dataReduced[16:]):]) {
		t.Fatal("did not preserve initialized data and relocate the explicit main entry")
	}
	if vm := os.Getenv("AMXX_RETURN_JUMP_VM_CHECK"); vm != "" {
		verifyReturnJumpOriginalVM(t, vm, original, smaller, false)
		verifyReturnJumpOriginalVM(t, vm, dataImage.Data, dataReduced, true)
	}
}

func verifyReturnJumpOriginalVM(t *testing.T, vm string, before, after []byte, hasMain bool) {
	t.Helper()
	var cases []string
	add := func(name string, input, result int) {
		cases = append(cases, name, strconv.Itoa(input), strconv.Itoa(result))
	}
	for _, n := range []int{0, 1, 3, 4, 16, 33, 128} {
		mix := 17
		for i := 0; i < n; i++ {
			multiplier := 5
			if i&1 != 0 {
				multiplier = 3
			}
			mix = (mix*multiplier + i) % 4093
		}
		add("loop_mix", n, mix)
		values := [16]int{}
		for i := range values {
			values[i] = [4]int{7, 13, 17, 23}[i&3] + i
		}
		total := 0
		for i := 0; i < n; i++ {
			slot := i & 15
			total += values[slot]
			values[slot] = (values[slot] + 1) & 63
		}
		add("array_switch", n, total)
	}
	for _, depth := range []int{-1, 0, 1, 3, 16, 64} {
		add("call_stack", depth, max(depth, 0)*(max(depth, 0)+1)/2)
	}
	if hasMain {
		add("@main", 0, 13)
	}
	run := func(dir, name string, image []byte) []byte {
		t.Helper()
		path := filepath.Join(dir, name)
		var plugin bytes.Buffer
		if err := amxx.WritePlugin(&plugin, image); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, plugin.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, vm, append([]string{path}, cases...)...)
		if runner := os.Getenv("AMXX_VM_RUNNER"); runner != "" {
			cmd = exec.CommandContext(ctx, runner, append([]string{vm, path}, cases...)...)
		}
		log, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("original VM rejected %s: %v\n%s", name, err, log)
		}
		return log
	}
	dir := t.TempDir()
	want := run(dir, "before.amxx", before)
	got := run(dir, "after.amxx", after)
	if !bytes.Equal(got, want) {
		t.Fatalf("VM traces differ:\noriginal:\n%s\nrelocated:\n%s", want, got)
	}
	t.Logf("original AMX VM matched %d calls", len(cases)/3)
}
