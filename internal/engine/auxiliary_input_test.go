package engine

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAuxiliaryInputRegistryOwnsBufferedReaders(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "plain.rsp")
	if err := os.WriteFile(name, []byte("-d0\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	first, second := new(compilerContext), new(compilerContext)
	a, b := first.auxiliary.open(name), second.auxiliary.open(name)
	if a == 0 || a != b {
		t.Fatalf("expected separate handle namespaces: first %d, second %d", a, b)
	}
	t.Cleanup(first.auxiliary.closeAll)
	t.Cleanup(second.auxiliary.closeAll)
	if got := getCompilerInputByte(first, a); got != '-' || tellCompilerInput(first, a) != 1 || tellCompilerInput(second, b) != 0 {
		t.Fatal("buffered reads share their position or report the physical cursor")
	}
	seekCompilerInput(first, a, 1, io.SeekCurrent)
	if got := getCompilerInputByte(first, a); got != '0' {
		t.Fatalf("current-relative seek missed the logical position: %q", got)
	}
	seekCompilerInput(first, a, 0, io.SeekEnd)
	if pos := tellCompilerInput(first, a); pos != 5 || getCompilerInputByte(first, a) != -1 {
		t.Fatalf("unexpected end position: %d", pos)
	}
	raw := first.auxiliary.files[a].file
	first.auxiliary.closeAll()
	if _, err := raw.Stat(); err == nil || len(first.auxiliary.files) != 0 || getCompilerInputByte(second, b) != '-' {
		t.Fatal("closing one invocation must release only its own stream")
	}
}
