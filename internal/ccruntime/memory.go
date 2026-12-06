// Package ccruntime implements the C ABI operations used by the WASI Pawn engine
// and by the portable zlib translation. Both use a 64-bit Go pointer ABI.
package ccruntime

import (
	"errors"
	"math"
	"math/bits"
	"os"
	"sync"
	"unsafe"
)

type TLS struct {
	stack  []frame
	depth  int
	files  map[uintptr]*os.File
	blocks map[uintptr][]byte
	next   uintptr
}

type frame struct {
	data []byte
	size int
}

func NewTLS() *TLS {
	return &TLS{files: make(map[uintptr]*os.File), blocks: make(map[uintptr][]byte)}
}

func (t *TLS) Close() {
	for _, file := range t.files {
		_ = file.Close()
	}
	clear(t.files)
	// Release ordinary C allocation roots even on an aborted invocation.
	clear(t.blocks)
	t.stack = nil
	t.depth = 0
}

func (t *TLS) Alloc(size int) uintptr {
	if t.depth == len(t.stack) {
		t.stack = append(t.stack, frame{})
	}
	slot := &t.stack[t.depth]
	if len(slot.data) < size {
		slot.data = make([]byte, max(8, size))
	}
	slot.size = size
	t.depth++
	return uintptr(unsafe.Pointer(unsafe.SliceData(slot.data)))
}

func (t *TLS) Free(size int) {
	t.depth--
	if t.stack[t.depth].size != size {
		panic("unbalanced compiler stack allocation")
	}
}

// Only allocations without a TLS use the shared registry.
var sharedHeap = struct {
	sync.Mutex
	blocks map[uintptr][]byte
}{blocks: make(map[uintptr][]byte)}

func ptr(p uintptr) unsafe.Pointer { return unsafe.Add(nil, p) }

func GoBytes(p uintptr, size int) []byte {
	return unsafe.Slice((*byte)(ptr(p)), size)
}

func GoString(p uintptr) string {
	if p == 0 {
		return ""
	}
	return string(GoBytes(p, int(Xstrlen(nil, p))))
}

func CString(s string) (uintptr, error) {
	p := Xmalloc(nil, uint64(len(s))+1)
	if p == 0 {
		return 0, errors.New("allocate C string")
	}
	copy(GoBytes(p, len(s)), s)
	return p, nil
}

func Xmalloc(t *TLS, size uint64) uintptr {
	if size > math.MaxInt32 {
		return 0
	}
	data := make([]byte, max(1, int(size)))
	address := uintptr(unsafe.Pointer(unsafe.SliceData(data)))
	if t != nil {
		t.blocks[address] = data
	} else {
		sharedHeap.Lock()
		sharedHeap.blocks[address] = data
		sharedHeap.Unlock()
	}
	return address
}

func Xcalloc(t *TLS, count, size uint64) uintptr {
	high, low := bits.Mul64(count, size)
	if high != 0 {
		return 0
	}
	return Xmalloc(t, low)
}

func Xfree(t *TLS, address uintptr) {
	if address == 0 {
		return
	}
	if t != nil {
		if _, ok := t.blocks[address]; ok {
			delete(t.blocks, address)
			return
		}
	}
	// The libc-compatible CString entry point allocates without a TLS, but
	// generated code may free that pointer from its current invocation.
	sharedHeap.Lock()
	delete(sharedHeap.blocks, address)
	sharedHeap.Unlock()
}

func Xrealloc(t *TLS, address uintptr, size uint64) uintptr {
	if address == 0 {
		return Xmalloc(t, size)
	}
	if size == 0 {
		Xfree(t, address)
		return 0
	}
	if t != nil {
		if old, ok := t.blocks[address]; ok {
			p := Xmalloc(t, size)
			if p == 0 {
				return 0
			}
			copy(t.blocks[p], old)
			delete(t.blocks, address)
			return p
		}
	}
	// Preserve ownership when resizing a process-owned C string.
	p := Xmalloc(nil, size)
	if p == 0 {
		return 0
	}
	sharedHeap.Lock()
	copy(sharedHeap.blocks[p], sharedHeap.blocks[address])
	delete(sharedHeap.blocks, address)
	sharedHeap.Unlock()
	return p
}

// Go 1.26.0 on amd64 can panic during SSA lowering when this copy is
// inlined at a call site with a constant size and uintptr arguments.
//
//go:noinline
func Xmemcpy(_ *TLS, dst, src uintptr, size uint64) uintptr {
	copy(GoBytes(dst, int(size)), GoBytes(src, int(size)))
	return dst
}

func Xmemmove(t *TLS, dst, src uintptr, size uint64) uintptr {
	return Xmemcpy(t, dst, src, size)
}

func Xmemset(_ *TLS, p uintptr, value int32, size uint64) uintptr {
	data := GoBytes(p, int(size))
	if byte(value) == 0 {
		clear(data)
	} else {
		for i := range data {
			data[i] = byte(value)
		}
	}
	return p
}

func X__assert_fail(_ *TLS, assertion, filename uintptr, line int32, function uintptr) {
	panic(assertionError{GoString(assertion), GoString(filename), line, GoString(function)})
}
