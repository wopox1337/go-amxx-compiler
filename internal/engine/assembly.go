package engine

import (
	"bytes"
	"os"

	"modernc.org/libc"
)

// assemblyStream holds the text emitted by the frontend and read by the
// assembler. Each invocation has at most one open assembly stream.
type assemblyStream struct {
	path   string
	data   []byte
	offset int
}

var assemblyOutput *assemblyStream

const assemblyHandle = uintptr(1)

func pc_openasm(_ *libc.TLS, filename uintptr) uintptr {
	assemblyOutput = &assemblyStream{
		path: libc.GoString(filename),
		data: make([]byte, 0, 4096),
	}
	return assemblyHandle
}

func pc_closeasm(_ *libc.TLS, handle uintptr, discard int32) {
	stream := assemblyAt(handle)
	if discard == 0 {
		// The legacy compiler treats an optional text dump as best effort.
		_ = os.WriteFile(stream.path, stream.data, 0o666)
	}
	assemblyOutput = nil
}

func pc_resetasm(_ *libc.TLS, handle uintptr) {
	assemblyAt(handle).offset = 0
}

func pc_writeasm(_ *libc.TLS, handle, text uintptr) int32 {
	stream := assemblyAt(handle)
	line := libc.GoString(text)
	replaced := copy(stream.data[stream.offset:], line)
	stream.data = append(stream.data, line[replaced:]...)
	stream.offset += len(line)
	return 1
}

func pc_readasm(_ *libc.TLS, handle, into uintptr, size int32) uintptr {
	if size <= 1 {
		return 0
	}
	stream := assemblyAt(handle)
	if stream.offset == len(stream.data) {
		return 0
	}
	end := min(len(stream.data), stream.offset+int(size)-1)
	line := stream.data[stream.offset:end]
	if newline := bytes.IndexByte(line, '\n'); newline >= 0 {
		line = line[:newline+1]
	}
	dst := libc.GoBytes(into, int(size))
	copy(dst, line)
	dst[len(line)] = 0
	stream.offset += len(line)
	return into
}

func assemblyAt(handle uintptr) *assemblyStream {
	if handle != assemblyHandle || assemblyOutput == nil {
		panic("invalid Pawn assembly stream")
	}
	return assemblyOutput
}
