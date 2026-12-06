package ccruntime

import (
	"bytes"
	"testing"
)

func TestAllocationOwnership(t *testing.T) {
	first, second := NewTLS(), NewTLS()
	defer second.Close()
	a := Xmalloc(first, 4)
	copy(GoBytes(a, 4), "pawn")
	b := Xcalloc(second, 2, 4)
	if a == b || len(first.blocks) != 1 || len(second.blocks) != 1 {
		t.Fatalf("unexpected allocation roots: first=%d second=%d", len(first.blocks), len(second.blocks))
	}
	a = Xrealloc(first, a, 16)
	if a == 0 || !bytes.Equal(GoBytes(a, 4), []byte("pawn")) || len(first.blocks) != 1 {
		t.Fatal("resizing local allocation lost data or roots")
	}
	first.Close()
	if len(first.blocks) != 0 || len(second.blocks) != 1 {
		t.Fatal("closing one TLS did not isolate allocation lifetime")
	}
	if got := GoBytes(b, 8); !bytes.Equal(got, make([]byte, 8)) {
		t.Fatalf("second invocation data changed: %v", got)
	}
}

func TestCStringOwnershipRemainsShared(t *testing.T) {
	first, second := NewTLS(), NewTLS()
	defer second.Close()
	value, err := CString("pawn")
	if err != nil {
		t.Fatal(err)
	}
	value = Xrealloc(first, value, 20)
	first.Close()
	if got := GoString(value); got != "pawn" {
		t.Fatalf("resizing a shared string changed its lifetime or contents: %q", got)
	}
	Xfree(second, value)
	sharedHeap.Lock()
	_, stillRooted := sharedHeap.blocks[value]
	sharedHeap.Unlock()
	if stillRooted {
		t.Fatal("freeing a shared string left it rooted")
	}
}
