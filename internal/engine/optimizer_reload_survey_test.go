package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

type stagedReload struct {
	register string
	value    uint32
}

// countStagedReloads counts adjacent equal literal loads into the same
// register in staged code. It is a census, not a legality or reachability
// proof. Labels, checkpoints, and unknown syntax break adjacency.
func countStagedReloads(assembly []byte) int {
	inCode, inProcedure := false, false
	var previous stagedReload
	count := 0
	for _, line := range bytes.Split(assembly, []byte{'\n'}) {
		code, _, _ := strings.Cut(string(line), ";")
		fields := strings.Fields(code)
		if len(fields) == 0 {
			continue
		}
		op := fields[0]
		switch op {
		case "CODE":
			inCode, inProcedure = len(fields) == 1, false
		case "DATA", "STKSIZE":
			inCode, inProcedure = false, false
		case "proc":
			inProcedure = inCode && len(fields) == 1
		}
		current := stagedReload{}
		if inProcedure {
			switch {
			case (op == "const.pri" || op == "const.alt") && len(fields) == 2:
				if number, err := strconv.ParseUint(fields[1], 16, 32); err == nil {
					current = stagedReload{register: op[len(op)-3:], value: uint32(number)}
				}
			case (op == "zero.pri" || op == "zero.alt") && len(fields) == 1:
				current = stagedReload{register: op[len(op)-3:]}
			}
		}
		if current.register != "" && current == previous {
			count++
		}
		previous = current
	}
	return count
}

func TestCountStagedReloads(t *testing.T) {
	assembly := []byte("DATA\nproc\nconst.pri a\nconst.pri a\nCODE\nproc\n" +
		"const.pri 0\n; comment only\nzero.pri\n" +
		"const.alt FFFFFFFF\nconst.alt ffffffff\n" +
		"const.alt 7\nl.0\nconst.alt 7\nbreak\nconst.alt 7\n" +
		"const.pri 3\nunknown\nconst.pri 3\nconst.alt 3\n")
	if got := countStagedReloads(assembly); got != 2 {
		t.Fatalf("got %d literal pairs, want two in code", got)
	}
}

func TestStagedReloadSurvey(t *testing.T) {
	readFixture := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("../compat/testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	const witness = "vm_optimizer_source_origin.sma"
	const header = "vm_optimizer_raw_reload.inc"
	const peephole = "public init_probe(flag) {\n    new score = 0;\n    if (flag) score = 9;\n    return score;\n}\n"
	fixture := fstest.MapFS{
		"workloads.sma": {Data: readFixture("benchmark/workloads.sma")},
		"peephole.sma":  {Data: []byte(peephole)},
		witness:         {Data: readFixture(witness)},
		header:          {Data: readFixture(header)},
	}

	for _, mode := range []string{"-d0", "-d3"} {
		for _, name := range []string{"workloads.sma", witness, "witness-raw", "peephole.sma"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				source, args := name, []string(nil)
				if name == "witness-raw" {
					source, args = witness, []string{"ADD_RELOAD=1"}
				}
				out := observeStagedOptimizer(t, fixture, source, mode, args...)
				wantPairs, wantOrigin := 0, rawEmissionAbsent
				if name == "witness-raw" {
					wantOrigin = rawEmissionPresent
					if mode == "-d0" {
						wantPairs = 1
					}
				}
				requireStagedReloadSurvey(t, out, wantPairs, wantOrigin)
				if name == "peephole.sma" {
					assembly := string(out.Data)
					localPush := strings.Contains(assembly, "\tpush.c 0\n")
					separateZero := strings.Contains(assembly, "\tzero.pri\n\tstor.s.pri fffffffc\n")
					if (mode == "-d0" && (!localPush || separateZero)) ||
						(mode == "-d3" && (localPush || !separateZero)) {
						t.Fatal("expected legacy local-zero peephole only with optimization enabled")
					}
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
					requireStagedReloadSurvey(t, observeStagedOptimizer(t, stock, name, mode), 0, rawEmissionAbsent)
				})
			}
		}
	})
}

func requireStagedReloadSurvey(t *testing.T, out Output, wantPairs int, wantOrigin rawEmissionStatus) {
	t.Helper()
	pairs := countStagedReloads(out.Data)
	if pairs != wantPairs || out.rawEmission != wantOrigin {
		t.Fatalf("reload census changed: pairs=%d want %d, raw provenance=%d want %d", pairs, wantPairs, out.rawEmission, wantOrigin)
	}
	t.Logf("%d literal reload pairs; raw emission observed: %t", pairs, out.rawEmission == rawEmissionPresent)
}

func observeStagedOptimizer(t *testing.T, source fs.FS, name, mode string, extra ...string) Output {
	t.Helper()
	open := func(_ context.Context, name string) (io.ReadCloser, int64, error) {
		f, err := source.Open(path.Clean(filepath.ToSlash(name)))
		if err != nil {
			return nil, 0, err
		}
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			f.Close()
			if err == nil {
				err = fmt.Errorf("not a file")
			}
			return nil, 0, err
		}
		return f, info.Size(), nil
	}
	var diagnostic bytes.Buffer
	args := append([]string{"amxxpc", name, mode, "-a", "-oresult", "-iinclude"}, extra...)
	out, err := compileScheduled(t.Context(), args, &diagnostic, nil, DefaultLimits(), Reproducibility{}, open, true, compilePermits, observeCompileLayout)
	if err != nil || out.Code > 1 || out.Kind != Assembly || len(out.Data) == 0 || out.rawEmission == rawEmissionUnobserved {
		t.Fatalf("no observed assembly: exit=%d, artifact=%d, raw=%d, err=%v\n%s", out.Code, out.Kind, out.rawEmission, err, diagnostic.String())
	}
	return out
}
