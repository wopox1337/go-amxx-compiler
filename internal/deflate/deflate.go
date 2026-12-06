// Package deflate emits the same zlib stream as the upstream AMXX driver.
package deflate

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/wopox1337/go-amxx-compiler/internal/ccruntime"
)

// Compress uses the default compression level from the bundled zlib 1.2.11.
func Compress(image []byte) ([]byte, error) {
	tls := ccruntime.NewTLS()
	defer tls.Close()
	length := uLong(len(image))
	size := compressBound(tls, length)
	buffer := make([]byte, int(size))
	outLength := tls.Alloc(8)
	defer tls.Free(8)
	*(*uLong)(__ccgo_ptr(outLength)) = size
	code := compress(tls, uintptr(unsafe.Pointer(unsafe.SliceData(buffer))), outLength,
		uintptr(unsafe.Pointer(unsafe.SliceData(image))), length)
	runtime.KeepAlive(image)
	if code != Z_OK {
		return nil, fmt.Errorf("zlib compression failed: %d", code)
	}
	return buffer[:*(*uLong)(__ccgo_ptr(outLength))], nil
}
