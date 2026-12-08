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
	build := func(pass compilePass, mode, compact string, code []byte, extra ...string) (Output, string) {
		t.Helper()
		open := func(_ context.Context, name string) (io.ReadCloser, int64, error) {
			if filepath.Base(strings.ReplaceAll(name, "\\", "/")) != "workloads.sma" {
				return nil, 0, os.ErrNotExist
			}
			return io.NopCloser(bytes.NewReader(code)), int64(len(code)), nil
		}
		args := append([]string{"amxxpc", "workloads.sma", mode, compact, "-oworkloads"}, extra...)
		var log bytes.Buffer
		out, err := compileScheduled(t.Context(), args, &log, nil, DefaultLimits(), Reproducibility{}, open, true, compilePermits, pass)
		if err != nil || out.Code > 1 || out.Kind != Image || len(out.Data) == 0 {
			t.Fatalf("compile %s %s: code=%d, error=%v, log=%s", mode, compact, out.Code, err, &log)
		}
		return out, log.String()
	}
	compile := func(mode, compact string, code []byte, extra ...string) Output {
		t.Helper()
		out, _ := build(observeCompileLayout, mode, compact, code, extra...)
		return out
	}
	plain := compile("-d0", "-C-", source)
	original := bytes.Clone(plain.Data)
	smaller, changed := pruneReturnJumps(plain.Data, plain.rawEmission, plain.dataAlignment)
	read := binary.LittleEndian.Uint32
	if plain.dataAlignment != 4 || !changed || len(original)-len(smaller) != 32 || read(original[16:])-read(smaller[16:]) != 32 {
		t.Fatalf("expected four jumps and 32 fewer logical bytes: changed=%v, image %d -> %d", changed, len(original), len(smaller))
	}
	if !bytes.Equal(plain.Data, original) || read(original[12:]) != read(smaller[12:]) ||
		read(original[24:])-read(original[16:]) != read(smaller[24:])-read(smaller[16:]) ||
		!bytes.Equal(original[read(original[16:]):], smaller[read(smaller[16:]):]) {
		t.Fatal("rewrite modified the input, data contents, or data/stack budget")
	}
	off, normalLog := build(regularCompile, "-d0", "-C-", source)
	on, optLog := build(pruneReturnJumpsInMemory, "-d0", "-C-", source)
	if off.dataAlignment != 0 || !bytes.Equal(off.Data, original) || !bytes.Equal(on.Data, smaller) ||
		off.Code != on.Code || off.Kind != on.Kind || off.Path != on.Path || normalLog != optLog {
		t.Fatal("private memory opt-in changed default output, status, or diagnostics")
	}
	for _, request := range []struct {
		wanted  int
		removes bool
	}{
		{16, true},
		{64, false},
	} {
		t.Run("alignment "+strconv.Itoa(request.wanted), func(t *testing.T) {
			flag := "-A" + strconv.Itoa(request.wanted)
			baseline, _ := build(observeCompileLayout, "-d0", "-C-", source, flag)
			optimized, _ := build(pruneReturnJumpsInMemory, "-d0", "-C-", source, flag)
			if baseline.dataAlignment != request.wanted || optimized.dataAlignment != request.wanted {
				t.Fatalf("effective alignment: normal=%d, optimized=%d, want=%d",
					baseline.dataAlignment, optimized.dataAlignment, request.wanted)
			}
			if !request.removes {
				if !bytes.Equal(baseline.Data, optimized.Data) {
					t.Fatal("edit changed an image whose alignment it cannot preserve")
				}
				return
			}
			if len(baseline.Data)-len(optimized.Data) != 32 {
				t.Fatal("aligned image did not lose four unreachable jumps")
			}
			for _, offset := range []int{0, 12, 16, 20, 24} {
				modulus := uint32(request.wanted)
				if read(optimized.Data[offset:])%modulus != read(baseline.Data[offset:])%modulus {
					t.Fatalf("output header field at %d changed its alignment residue", offset)
				}
			}
			if vm := os.Getenv("AMXX_RETURN_JUMP_VM_CHECK"); vm != "" {
				verifyReturnJumpOriginalVM(t, vm, baseline.Data, optimized.Data, false)
			}
		})
	}
	raw := bytes.Replace(source, []byte("    new value = 17;"), []byte("#emit const.pri 17\n    new value = 17;"), 1)
	rawBaseline := compile("-d0", "-C-", raw)
	rawOpt, _ := build(pruneReturnJumpsInMemory, "-d0", "-C-", raw)
	if rawOpt.rawEmission != rawEmissionPresent || !bytes.Equal(rawBaseline.Data, rawOpt.Data) {
		t.Fatal("memory opt-in rewrote a raw emission")
	}
	for _, fixture := range []struct {
		name string
		out  Output
	}{
		{"unobserved", Output{Data: original}},
		{"unknown alignment", Output{Data: original, rawEmission: rawEmissionAbsent}},
		{"compact", compile("-d0", "-C+", source)},
		{"checked", compile("-d1", "-C-", source)},
		{"debug", compile("-d2", "-C-", source)},
		{"raw emission", rawBaseline},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			before := bytes.Clone(fixture.out.Data)
			if got, changed := pruneReturnJumps(fixture.out.Data, fixture.out.rawEmission, fixture.out.dataAlignment); changed || !bytes.Equal(got, before) {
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
		out, changed := pruneReturnJumps(blocked, rawEmissionAbsent, plain.dataAlignment)
		if !changed || len(blocked)-len(out) != 24 {
			t.Fatal("expected exactly the three unreferenced jumps to be removed")
		}
		code = out[read(out[12:]):read(out[16:])]
		table = bytes.Index(code, cells(pawnCaseTable, 3))
		if table < 0 || read(code[table+8:]) != uint32(candidate) || read(code[candidate:]) != pawnJump {
			t.Fatal("did not preserve the case table's reference to the first jump")
		}
	})
	t.Run("disk is unchanged", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "workloads.sma")
		if err := os.WriteFile(path, source, 0o600); err != nil {
			t.Fatal(err)
		}
		args := []string{"amxxpc", path, "-d0", "-C-", "-o" + filepath.Join(dir, "workloads")}
		out, err := compileScheduled(t.Context(), args, nil, nil, DefaultLimits(), Reproducibility{}, nil, true, compilePermits, pruneReturnJumpsInMemory)
		if err != nil || out.Code > 1 || out.Kind != Image {
			t.Fatalf("disk compile returned %+v (%v)", out, err)
		}
		disk, err := os.ReadFile(out.Path)
		if err != nil || !bytes.Equal(disk, original) {
			t.Fatalf("opt-in changed disk output (%v)", err)
		}
	})
	const dataSetup = "new limit = 4093;\n"
	const main = "\nmain() { return element_value(1); }\n"
	withData := append([]byte(dataSetup), bytes.ReplaceAll(source, []byte("% 4093"), []byte("% limit"))...)
	withData = append(withData, main...)
	dataImage := compile("-d0", "-C-", withData)
	dataReduced, changed := pruneReturnJumps(dataImage.Data, dataImage.rawEmission, dataImage.dataAlignment)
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
