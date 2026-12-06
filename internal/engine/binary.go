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
	data     []byte
}

func pc_openbin(tls *compilerContext, filename uintptr) uintptr {
	if tls.input != nil {
		tls.files.binary = &binaryStream{}
		return binaryHandle
	}
	file, err := os.Create(tls.hostPath(libc.GoString(filename)))
	if err != nil {
		return 0
	}
	tls.files.binary = &binaryStream{file: file, writer: bufio.NewWriter(file)}
	return binaryHandle
}

func pc_closebin(tls *compilerContext, handle uintptr, discard int32) {
	output := binaryAt(tls, handle)
	if output.file == nil {
		if discard == 0 && tls.resources.err == nil {
			tls.artifact = output.data
		}
		tls.files.binary = nil
		return
	}
	_ = output.writer.Flush()
	_ = output.file.Close()
	if discard != 0 || tls.resources.err != nil {
		_ = os.Remove(output.file.Name())
	}
	tls.files.binary = nil
}

func pc_resetbin(tls *compilerContext, handle uintptr, offset binaryOffset) {
	output := binaryAt(tls, handle)
	if output.file == nil {
		output.position = int64(offset)
		return
	}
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
	if output.file == nil {
		output.writeMemory(libc.GoBytes(data, int(size)))
		return 1
	}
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
	if output.file == nil {
		output.writeMemory([]byte{0})
		return
	}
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

func (output *binaryStream) writeMemory(data []byte) {
	end := output.position + int64(len(data))
	if end > int64(len(output.data)) {
		output.data = append(output.data, make([]byte, int(end)-len(output.data))...)
	}
	copy(output.data[output.position:end], data)
	output.position = end
}
