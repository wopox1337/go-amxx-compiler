package compiler_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

// Execute the exact AMXX container returned by the public API, not an
// engine image rewrapped by the test. The original VM also checks each return
// against the expected result instead of only comparing the two builds.
func TestCompileExperimentalOriginalVM(t *testing.T) {
	vm := os.Getenv("AMXX_RETURN_JUMP_VM_CHECK")
	if vm == "" {
		t.Skip("requires the pinned original AMX VM from scripts/check-vm.sh")
	}
	source, err := os.ReadFile("../internal/compat/testdata/benchmark/workloads.sma")
	if err != nil {
		t.Fatal(err)
	}
	withData := append([]byte("new limit = 4093;\n"), bytes.ReplaceAll(source, []byte("% 4093"), []byte("% limit"))...)
	withData = append(withData, "\nmain() { return element_value(1); }\n"...)
	for _, tc := range []struct {
		name      string
		source    []byte
		compact   bool
		main      bool
		wantBytes int
		wantState compiler.OptimizationStatus
	}{
		{"plain", source, false, false, 32, compiler.OptimizationApplied},
		{"initialized-data-and-entry", withData, false, true, 32, compiler.OptimizationApplied},
		{"compact-fallback", withData, true, true, 0, compiler.OptimizationUnchanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := compiler.Request{SourcePath: "workloads.sma", Debug: compiler.DebugNone,
				Compact: tc.compact, FS: fstest.MapFS{"workloads.sma": {Data: tc.source}}}
			before, err := compiler.Compile(t.Context(), req)
			if err != nil || before.Artifact == nil {
				t.Fatalf("ordinary compile: %v %+v", err, before)
			}
			after, report, err := compiler.CompileExperimental(t.Context(), req, compiler.PruneReturnJumps)
			if err != nil || after.Artifact == nil || report.Status != tc.wantState || report.LogicalCodeBytesRemoved != tc.wantBytes {
				t.Fatalf("experimental compile: %v %+v (%+v)", err, after, report)
			}
			if tc.wantBytes == 0 && !bytes.Equal(before.Artifact.Bytes, after.Artifact.Bytes) {
				t.Fatal("expected byte-identical fallback container")
			}
			calls := []string{"loop_mix", "0", "17", "loop_mix", "3", "1282",
				"loop_mix", "33", "1665",
				"array_switch", "0", "0", "array_switch", "4", "66",
				"array_switch", "16", "360", "array_switch", "33", "745",
				"call_stack", "-1", "0", "call_stack", "16", "136", "call_stack", "32", "528"}
			if tc.main {
				calls = append(calls, "@main", "0", "13")
			}
			want := runOptimizerVM(t, vm, "before.amxx", before.Artifact.Bytes, calls)
			got := runOptimizerVM(t, vm, "after.amxx", after.Artifact.Bytes, calls)
			if !bytes.Equal(got, want) {
				t.Fatalf("original VM traces differ\nordinary:\n%s\nexperimental:\n%s", want, got)
			}
			t.Logf("original AMX VM matched %d calls for the packaged Go API", len(calls)/3)
		})
	}
	t.Run("tfc-include-fallback", func(t *testing.T) {
		upstream := os.Getenv("AMXX_UPSTREAM")
		if upstream == "" {
			t.Skip("requires the pinned AMX Mod X 1.10 checkout")
		}
		const source = "#include <amxmodx>\n#include <tfcx>\npublic probe(weapon) { return tfc_isgrenade(weapon); }\n"
		req := compiler.Request{
			SourcePath: "probe.sma", Debug: compiler.DebugNone, WarningsAsErrors: true,
			FS:  fstest.MapFS{"probe.sma": {Data: []byte(source)}},
			SDK: os.DirFS(filepath.Join(upstream, "plugins", "include")),
		}
		before, err := compiler.Compile(t.Context(), req)
		if err != nil || before.Artifact == nil {
			t.Fatalf("ordinary compilation: %v %+v", err, before)
		}
		after, report, err := compiler.CompileExperimental(t.Context(), req, compiler.PruneReturnJumps)
		if err != nil || report != (compiler.OptimizationReport{Status: compiler.OptimizationUnchanged}) || !reflect.DeepEqual(before, after) {
			t.Fatalf("expected byte-identical fallback with the stock includes: %v %+v", err, report)
		}
		calls := []string{
			"probe", "-1", "0", "probe", "0", "0", "probe", "8", "0", "probe", "23", "0",
			"probe", "24", "1", "probe", "25", "1", "probe", "26", "1", "probe", "27", "1",
			"probe", "28", "1", "probe", "29", "1", "probe", "30", "1", "probe", "31", "1",
			"probe", "32", "0", "probe", "255", "0",
		}
		want := runOptimizerVM(t, vm, "ordinary.amxx", before.Artifact.Bytes, calls)
		got := runOptimizerVM(t, vm, "opt-in.amxx", after.Artifact.Bytes, calls)
		if !bytes.Equal(got, want) {
			t.Fatalf("original VM traces differ\nordinary:\n%s\nopt-in:\n%s", want, got)
		}
		t.Logf("original AMX VM matched %d TFC stock-function calls; fallback AMXX size %d bytes", len(calls)/3, len(before.Artifact.Bytes))
	})
}

func runOptimizerVM(t *testing.T, vm, name string, data []byte, calls []string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	args := append([]string{path}, calls...)
	var cmd *exec.Cmd
	if runner := os.Getenv("AMXX_VM_RUNNER"); runner != "" {
		cmd = exec.CommandContext(ctx, runner, append([]string{vm}, args...)...)
	} else {
		cmd = exec.CommandContext(ctx, vm, args...)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("original VM rejected %s: %v\n%s", name, err, out)
	}
	return out
}
