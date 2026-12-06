package compat

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// A fixed source list catches omissions at checkout time. These are stock AMX
// Mod X plugins paired with the headers from their own GPL-licensed revision,
// not modern plugins compiled against an unrelated include directory.
func TestHistoricalSDKCorpus(t *testing.T) {
	reference := os.Getenv("AMXX_REFERENCE")
	sdk182, sdk190 := os.Getenv("AMXX_UPSTREAM_182"), os.Getenv("AMXX_UPSTREAM_190")
	if sdk182 == "" && sdk190 == "" {
		t.Skip("set AMXX_UPSTREAM_182 and AMXX_UPSTREAM_190 to test historical SDKs")
	}
	if reference == "" || sdk182 == "" || sdk190 == "" {
		t.Fatal("historical corpus requires AMXX_REFERENCE and both historical SDK paths")
	}
	reference = absolute(t, reference)
	goCompiler := buildCompiler(t)

	for _, sdk := range []struct {
		name, path string
	}{
		{"1.8.2", sdk182},
		{"1.9.0.5303", sdk190},
	} {
		t.Run(sdk.name, func(t *testing.T) {
			source := os.DirFS(filepath.Join(sdk.path, "plugins"))
			headers, err := fs.Sub(source, "include")
			if err != nil {
				t.Fatal(err)
			}
			if entries, err := fs.ReadDir(headers, "."); err != nil || len(entries) == 0 {
				t.Fatalf("no headers in historical SDK: %v", err)
			}
			for _, name := range []string{"admincmd.sma", "adminvote.sma", "mapchooser.sma", "timeleft.sma"} {
				for _, options := range []struct {
					name string
					args []string
				}{
					{"bounds", []string{"-d1"}},
					{"debug", []string{"-d2", "-S8192", "-t8"}},
					{"compact", []string{"-d0", "-C+"}},
				} {
					t.Run(name+"/"+options.name, func(t *testing.T) {
						t.Parallel()
						dir := t.TempDir()
						text, err := fs.ReadFile(source, name)
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dir, name), text, 0o644); err != nil {
							t.Fatal(err)
						}
						// Relative include locations work with the same test on
						// a native host and in the WASI launcher preopened root.
						if err := os.CopyFS(filepath.Join(dir, "include"), headers); err != nil {
							t.Fatal(err)
						}
						args := append([]string{name, "-iinclude", "-oresult"}, options.args...)
						want := runCompiler(t, reference, dir, args)
						got := runCompiler(t, goCompiler, dir, args)
						if want.exit != 0 || len(want.files["result.amxx"]) == 0 ||
							got.exit != 0 || len(got.files["result.amxx"]) == 0 {
							t.Fatalf("both builds must produce a plugin; reference (%d):\n%s\nGo (%d):\n%s",
								want.exit, want.stdout, got.exit, got.stdout)
						}
						compare(t, got, want)
					})
				}
			}
		})
	}
}
