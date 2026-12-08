package engine

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

var packagedPawnPath = regexp.MustCompile(`^  '([A-Za-z0-9._/-]+\.sma)',$`)

// packagedPawnSources reads the pinned release list as data. It does not
// import or execute the upstream Python build file.
func packagedPawnSources(t *testing.T, root string) []string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, "AMBuilder"))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.ReplaceAll(contents, []byte("\r\n"), []byte("\n")), []byte("\n"))
	var names []string
	seen := map[string]bool{}
	inList, ended := false, false
	for _, line := range lines {
		if bytes.Equal(line, []byte("files = [")) {
			inList = true
			continue
		}
		if !inList {
			continue
		}
		if bytes.Equal(line, []byte("]")) {
			ended = true
			break
		}
		match := packagedPawnPath.FindSubmatch(line)
		if len(match) != 2 {
			t.Fatalf("unexpected packaged plugin entry: %q", line)
		}
		name := string(match[1])
		if !fs.ValidPath(name) || seen[name] {
			t.Fatalf("nonlocal or duplicate plugin name: %q", name)
		}
		seen[name] = true
		names = append(names, name)
	}
	if !ended || len(names) != 48 {
		t.Fatalf("unexpected pinned SDK package list: complete=%t count=%d", ended, len(names))
	}
	return names
}

func TestPackagedOptimizerCorpus(t *testing.T) {
	upstream := os.Getenv("AMXX_UPSTREAM")
	if upstream == "" {
		t.Skip("requires pinned AMX Mod X 1.10 checkout")
	}
	root := filepath.Join(upstream, "plugins")
	names := packagedPawnSources(t, root)
	stock := os.DirFS(root)
	for _, mode := range []string{"-d0", "-d3"} {
		t.Run(mode, func(t *testing.T) {
			runs, local, reload := 0, 0, 0
			for _, name := range append(names, "admin_sql.amxx") {
				if !t.Run(name, func(t *testing.T) {
					source, extra := name, []string(nil)
					if name == "admin_sql.amxx" {
						source, extra = "admin.sma", []string{"USING_SQL=1"}
					}
					out := observeStagedOptimizer(t, stock, source, mode, extra...)
					uses, pairs := stagedLocalConstantUses(out.Data), countStagedReloads(out.Data)
					var want []localConstantUse
					if mode == "-d0" && name == "dod/stats.sma" {
						want = []localConstantUse{{"load.s.pri", -4100, 0}}
						const staged = "\tzero.s ffffeffc\n\t;$exp\n\tload.s.pri ffffeffc\n\tpush.pri\n"
						if !bytes.Contains(out.Data, []byte(staged)) {
							t.Fatal("expected the zero/store, reload and push sequence")
						}
					}
					if !slices.Equal(uses, want) || pairs != 0 || out.rawEmission != rawEmissionAbsent {
						t.Fatalf("packaged survey changed: local=%+v want=%+v reload=%d raw=%d", uses, want, pairs, out.rawEmission)
					}
					runs++
					local += len(uses)
					reload += pairs
					if len(uses) != 0 {
						t.Logf("%d stack-local constant reads: %+v", len(uses), uses)
					}
				}) {
					return
				}
			}
			t.Logf("%d packaged plugin/define combinations: %d stack-local constant reads, %d adjacent reload pairs, raw emission absent", runs, local, reload)
		})
	}
}
