package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOneShotDoesNotWriteArtifacts(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "pawnproject.json")
	source := filepath.Join(root, "test.sma")
	if err := os.WriteFile(config, []byte(`{"targets":[{"name":"hello","source":"test.sma"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("public hello() { return 42; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, log bytes.Buffer
	args := []string{"-once", "-config", config}
	if got := run(context.Background(), args, &out, &log); got != 0 || !strings.Contains(out.String(), "hello: test.amxx") || log.Len() != 0 {
		t.Fatalf("pawnwatch exit %d: out=%q log=%q", got, &out, &log)
	}
	dir, err := os.ReadDir(root)
	if err != nil || len(dir) != 2 {
		t.Fatalf("unexpected files: %v, %v", dir, err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	log.Reset()
	if got := run(context.Background(), args, &out, &log); got != 1 || out.Len() != 0 || log.Len() == 0 {
		t.Fatalf("failed build exit %d: out=%q log=%q", got, &out, &log)
	}
}

func TestConfiguredRootCannotEscapeProject(t *testing.T) {
	project, outside := t.TempDir(), t.TempDir()
	config := filepath.Join(project, "pawnproject.json")
	if err := os.Symlink(outside, filepath.Join(project, "external")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	if err := os.WriteFile(config, []byte(`{"workspace":"external","targets":[{"name":"hello","source":"test.sma"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, log bytes.Buffer
	if got := run(context.Background(), []string{"-once", "-config", config}, &out, &log); got != 2 || out.Len() != 0 || log.Len() == 0 {
		t.Fatalf("escaped root exit %d: out=%q log=%q", got, &out, &log)
	}
}
