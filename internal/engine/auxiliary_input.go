package engine

import (
	"bufio"
	"io"
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// Response files, pawn.cfg and codepage tables use these read-only handles.
// No handle is entered in the host C FILE table or shared across invocations.
type auxiliaryInput struct {
	file   *os.File
	reader *bufio.Reader
}

type auxiliaryInputs struct {
	files map[uintptr]*auxiliaryInput
	next  uintptr
}

func (inputs *auxiliaryInputs) open(path string) uintptr {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	if inputs.files == nil {
		inputs.files = make(map[uintptr]*auxiliaryInput)
	}
	inputs.next++
	inputs.files[inputs.next] = &auxiliaryInput{file: file, reader: bufio.NewReader(file)}
	return inputs.next
}

func (inputs *auxiliaryInputs) close(handle uintptr) {
	if file := inputs.files[handle]; file != nil {
		_ = file.file.Close()
		delete(inputs.files, handle)
	}
}

func (inputs *auxiliaryInputs) closeAll() {
	for handle := range inputs.files {
		inputs.close(handle)
	}
}

func openCompilerInput(tls *compilerContext, name, _ uintptr) uintptr {
	// All compiler callers open "r" or "rt". The tokenizer and codepage line
	// reader already accept raw CRLF, so no host text mode is needed.
	return tls.auxiliary.open(tls.hostPath(libc.GoString(name)))
}

func closeCompilerInput(tls *compilerContext, handle uintptr) {
	tls.auxiliary.close(handle)
}

func seekCompilerInput(tls *compilerContext, handle uintptr, offset int64, origin int32) {
	stream := tls.auxiliary.files[handle]
	if stream == nil {
		return
	}
	if origin == io.SeekCurrent {
		offset -= int64(stream.reader.Buffered())
	}
	if _, err := stream.file.Seek(offset, int(origin)); err == nil {
		stream.reader.Reset(stream.file)
	}
}

func tellCompilerInput(tls *compilerContext, handle uintptr) int64 {
	if stream := tls.auxiliary.files[handle]; stream != nil {
		if position, err := stream.file.Seek(0, io.SeekCurrent); err == nil {
			return position - int64(stream.reader.Buffered())
		}
	}
	return -1
}

func readCompilerInput(tls *compilerContext, address uintptr, count uint64, handle uintptr) {
	if stream := tls.auxiliary.files[handle]; stream != nil && count != 0 {
		_, _ = io.ReadFull(stream.reader, libc.GoBytes(address, int(count)))
	}
}

func getCompilerInputByte(tls *compilerContext, handle uintptr) int32 {
	if stream := tls.auxiliary.files[handle]; stream != nil {
		if b, err := stream.reader.ReadByte(); err == nil {
			return int32(b)
		}
	}
	return -1
}
