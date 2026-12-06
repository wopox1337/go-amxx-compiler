package engine

import (
	"bytes"
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// assemblyStream holds the text emitted by the frontend and read by the
// assembler. Each invocation has at most one open assembly stream.
type assemblyStream struct {
	path   string
	data   []byte
	offset int
}

const assemblyHandle = uintptr(1)

func pc_openasm(tls *compilerContext, filename uintptr) uintptr {
	tls.files.assembly = &assemblyStream{
		path: libc.GoString(filename),
		data: make([]byte, 0, 4096),
	}
	return assemblyHandle
}

func pc_closeasm(tls *compilerContext, handle uintptr, discard int32) {
	stream := assemblyAt(tls, handle)
	if discard == 0 && tls.resources.err == nil {
		if tls.input != nil {
			tls.artifact = stream.data
		} else {
			// The legacy compiler treats an optional text dump as best effort.
			_ = os.WriteFile(tls.hostPath(stream.path), stream.data, 0o666)
		}
	}
	tls.files.assembly = nil
}

func pc_resetasm(tls *compilerContext, handle uintptr) {
	assemblyAt(tls, handle).offset = 0
}

func pc_writeasm(tls *compilerContext, handle, text uintptr) int32 {
	stream := assemblyAt(tls, handle)
	line := libc.GoString(text)
	tls.limitOutput(int64(stream.offset) + int64(len(line)))
	replaced := copy(stream.data[stream.offset:], line)
	stream.data = append(stream.data, line[replaced:]...)
	stream.offset += len(line)
	return 1
}

func pc_readasm(tls *compilerContext, handle, into uintptr, size int32) uintptr {
	tls.checkpoint()
	if size <= 1 {
		return 0
	}
	stream := assemblyAt(tls, handle)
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

func assemblyAt(tls *compilerContext, handle uintptr) *assemblyStream {
	if handle != assemblyHandle || tls.files.assembly == nil {
		panic("invalid Pawn assembly stream")
	}
	return tls.files.assembly
}
