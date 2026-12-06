package engine

import (
	"bufio"
	"io"
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

const binaryHandle = uintptr(1)

type binaryStream struct {
	file     *os.File
	writer   *bufio.Writer
	position int64
}

func pc_openbin(tls *compilerContext, filename uintptr) uintptr {
	file, err := os.Create(libc.GoString(filename))
	if err != nil {
		return 0
	}
	tls.files.binary = &binaryStream{file: file, writer: bufio.NewWriter(file)}
	return binaryHandle
}

func pc_closebin(tls *compilerContext, handle uintptr, discard int32) {
	output := binaryAt(tls, handle)
	_ = output.writer.Flush()
	_ = output.file.Close()
	if discard != 0 || tls.resources.err != nil {
		_ = os.Remove(output.file.Name())
	}
	tls.files.binary = nil
}

func pc_resetbin(tls *compilerContext, handle uintptr, offset binaryOffset) {
	output := binaryAt(tls, handle)
	if err := output.writer.Flush(); err != nil {
		tls.state.writeerror = 1
		return
	}
	position, err := output.file.Seek(int64(offset), io.SeekStart)
	if err != nil {
		tls.state.writeerror = 1
		return
	}
	output.position = position
}

func pc_writebin(tls *compilerContext, handle, data uintptr, size int32) int32 {
	output := binaryAt(tls, handle)
	tls.limitOutput(output.position + int64(size))
	n, err := output.writer.Write(libc.GoBytes(data, int(size)))
	output.position += int64(n)
	if err != nil {
		return 0
	}
	return 1
}

func writeBinaryPadding(tls *compilerContext, handle uintptr) {
	output := binaryAt(tls, handle)
	tls.limitOutput(output.position + 1)
	if err := output.writer.WriteByte(0); err != nil {
		tls.state.writeerror = 1
		return
	}
	output.position++
}

func pc_lengthbin(tls *compilerContext, handle uintptr) binaryOffset {
	return binaryOffset(binaryAt(tls, handle).position)
}

func binaryAt(tls *compilerContext, handle uintptr) *binaryStream {
	if handle != binaryHandle || tls.files.binary == nil {
		panic("invalid Pawn binary stream")
	}
	return tls.files.binary
}
