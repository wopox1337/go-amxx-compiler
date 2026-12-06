package engine

import (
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
	name := libc.GoString(filename)
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return 0
	}
	data, err := os.ReadFile(name)
	if err != nil || len(data) == 0 {
		return 0
	}
	return tls.files.addSource(&sourceFile{data: data})
}

func pc_createsrc(tls *compilerContext, filename uintptr) uintptr {
	file, err := os.Create(libc.GoString(filename))
	if err != nil {
		return 0
	}
	return tls.files.addSource(&sourceFile{writer: file})
}

func pc_closesrc(tls *compilerContext, handle uintptr) {
	stream := tls.files.sources[handle]
	if stream == nil {
		return
	}
	if stream.writer != nil {
		_, _ = stream.writer.Write(stream.data)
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
	stream.data = append(stream.data, libc.GoString(text)...)
	return 0
}
