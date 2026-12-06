package ccruntime

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

func (t *TLS) register(file *os.File) uintptr {
	t.next++
	t.files[t.next] = file
	return t.next
}

func Xfopen(t *TLS, name, mode uintptr) uintptr {
	var flags int
	switch GoString(mode)[0] {
	case 'w':
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	case 'a':
		flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
	default:
		flags = os.O_RDONLY
	}
	if strings.Contains(GoString(mode), "+") {
		flags = flags&^os.O_WRONLY | os.O_RDWR
	}
	file, err := os.OpenFile(GoString(name), flags, 0o666)
	if err != nil {
		return 0
	}
	return t.register(file)
}

func Xfclose(t *TLS, handle uintptr) int32 {
	file := t.files[handle]
	if file == nil {
		return -1
	}
	delete(t.files, handle)
	if err := file.Close(); err != nil {
		return -1
	}
	return 0
}

func Xfseek(t *TLS, handle uintptr, offset int64, origin int32) int32 {
	if _, err := t.files[handle].Seek(offset, int(origin)); err != nil {
		return -1
	}
	return 0
}

func Xftell(t *TLS, handle uintptr) int64 {
	position, err := t.files[handle].Seek(0, io.SeekCurrent)
	if err != nil {
		return -1
	}
	return position
}

func Xfread(t *TLS, into uintptr, size, count uint64, handle uintptr) uint64 {
	if size == 0 || count == 0 {
		return 0
	}
	n, _ := io.ReadFull(t.files[handle], GoBytes(into, int(size*count)))
	return uint64(n) / size
}

func Xfgetc(t *TLS, handle uintptr) int32 {
	var b [1]byte
	if n, _ := t.files[handle].Read(b[:]); n == 1 {
		return int32(b[0])
	}
	return -1
}

func Xaccess(_ *TLS, path uintptr, mode int32) int32 {
	name := GoString(path)
	if mode&4 != 0 {
		file, err := os.Open(name)
		if err != nil {
			return -1
		}
		_ = file.Close()
		return 0
	}
	if _, err := os.Stat(name); err != nil {
		return -1
	}
	return 0
}

func Xmkstemp(t *TLS, template uintptr) int32 {
	original := GoString(template)
	dir, pattern := filepath.Split(original)
	pattern = strings.TrimSuffix(pattern, "XXXXXX")
	// The host need only preopen the project directory. Keep a multi-source
	// intermediate there when the native /tmp name is outside that preopen.
	for _, parent := range []string{dir, "."} {
		file, err := os.CreateTemp(parent, pattern)
		if err != nil {
			continue
		}
		path := file.Name()
		if len(path) <= len(original) {
			copy(GoBytes(template, len(original)+1), path+"\x00")
			return int32(t.register(file))
		}
		_ = file.Close()
		_ = os.Remove(path)
	}
	return -1
}

func Xclose(t *TLS, handle int32) int32 { return Xfclose(t, uintptr(handle)) }
