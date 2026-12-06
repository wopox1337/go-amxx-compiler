package engine

import (
	"fmt"
	"io"
	"math"
	"os"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

type sourceFile struct {
	writer *os.File
	data   []byte
	offset int
}

func (fs *compilerFiles) addSource(source *sourceFile) uintptr {
	fs.nextSource++
	fs.sources[fs.nextSource] = source
	return fs.nextSource
}

func pc_opensrc(tls *compilerContext, filename uintptr) uintptr {
	tls.checkpoint()
	name := libc.GoString(filename)
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return 0
	}

	// Limit the actual read as well as the size reported by Stat. A file can
	// change between those operations.
	budget := int64(math.MaxInt64 - 1)
	if max := tls.resources.limits.SourceBytes; max > 0 {
		budget = min(budget, max)
	}
	if max := tls.resources.limits.InputBytes; max > 0 {
		budget = min(budget, max-tls.resources.inputBytes)
	}
	reject := func() { tls.abortCompile(fmt.Errorf("compiler source byte limit exceeded while reading %q", name)) }
	if info.Size() > budget {
		reject()
	}
	file, err := os.Open(name)
	if err != nil {
		return 0
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, budget+1))
	tls.checkpoint()
	if err != nil || len(data) == 0 {
		return 0
	}
	if int64(len(data)) > budget {
		reject()
	}
	if tls.resources.limits.InputBytes > 0 {
		tls.resources.inputBytes += int64(len(data))
	}
	return tls.files.addSource(&sourceFile{data: data})
}

func pc_createsrc(tls *compilerContext, filename uintptr) uintptr {
	file, err := os.Create(libc.GoString(filename))
	if err != nil {
		return 0
	}
	tls.temporarySource = file.Name()
	return tls.files.addSource(&sourceFile{writer: file})
}

func pc_closesrc(tls *compilerContext, handle uintptr) {
	stream := tls.files.sources[handle]
	if stream == nil {
		return
	}
	if stream.writer != nil {
		if tls.resources.err == nil {
			_, _ = stream.writer.Write(stream.data)
		}
		_ = stream.writer.Close()
	}
	delete(tls.files.sources, handle)
}

func pc_getpossrc(tls *compilerContext, handle uintptr) uintptr {
	return uintptr(tls.files.sources[handle].offset)
}

func pc_resetsrc(tls *compilerContext, handle, offset uintptr) {
	tls.files.sources[handle].offset = int(offset)
}

func pc_eofsrc(tls *compilerContext, handle uintptr) int32 {
	stream := tls.files.sources[handle]
	if stream.offset == len(stream.data) {
		return 1
	}
	return 0
}

func pc_readsrc(tls *compilerContext, handle, into uintptr, limit int32) uintptr {
	tls.checkpoint()
	if max := tls.resources.limits.SourceReads; max > 0 {
		if tls.resources.reads == max {
			tls.abortCompile(fmt.Errorf("compiler source read limit exceeded (%d)", max))
		}
		tls.resources.reads++
	}
	stream := tls.files.sources[handle]
	if stream.offset == len(stream.data) {
		return 0
	}
	dst := libc.GoBytes(into, int(limit)+1)
	n := stream.readLine(dst[:limit])
	dst[n] = 0
	return into
}

func (s *sourceFile) readLine(dst []byte) int {
	n := 0
	for n < len(dst) && s.offset < len(s.data) {
		value := s.data[s.offset]
		s.offset++
		dst[n] = value
		n++
		switch value {
		case '\n':
			return n
		case '\r':
			if s.offset < len(s.data) && s.data[s.offset] == '\n' {
				s.offset++
				if n < len(dst) {
					dst[n] = '\n'
					n++
				}
			}
			return n
		}
	}
	return n
}

func pc_writesrc(tls *compilerContext, handle, text uintptr) int32 {
	stream := tls.files.sources[handle]
	line := libc.GoString(text)
	tls.limitOutput(int64(len(stream.data)) + int64(len(line)))
	stream.data = append(stream.data, line...)
	return 0
}
