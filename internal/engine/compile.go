// Package engine connects the translated Pawn compiler to the Go driver.
package engine

import (
	"fmt"
	"unsafe"

	"modernc.org/libc"
)

// Output describes the artifacts and exit status of one compiler invocation.
type Output struct {
	Code  int
	Image string
}

type compilerFiles struct {
	assembly   *assemblyStream
	sources    map[uintptr]*sourceFile
	nextSource uintptr
}

var files *compilerFiles

// Compile runs the Pawn compiler with argv including its program name.
// The underlying compiler owns process-wide state. Call Compile only once.
func Compile(argv []string) (Output, error) {
	tls := libc.NewTLS()
	defer tls.Close()

	files = &compilerFiles{sources: make(map[uintptr]*sourceFile)}
	defer func() {
		for handle := range files.sources {
			pc_closesrc(tls, handle)
		}
		files = nil
	}()
	argvBytes := (len(argv) + 1) * int(unsafe.Sizeof(uintptr(0)))
	argvAddress := libc.Xcalloc(tls, 1, size_t(argvBytes))
	if argvAddress == 0 {
		return Output{}, fmt.Errorf("allocate compiler argument vector")
	}
	defer libc.Xfree(tls, argvAddress)
	pointers := unsafe.Slice((*uintptr)(__ccgo_ptr(argvAddress)), len(argv)+1)
	for i, arg := range argv {
		value, err := libc.CString(arg)
		if err != nil {
			return Output{}, fmt.Errorf("allocate compiler argument: %w", err)
		}
		pointers[i] = value
		defer libc.Xfree(tls, value)
	}

	output := Output{Code: int(pc_compile(tls, int32(len(argv)), argvAddress))}
	if output.Code <= 1 && sc_listing == 0 && sc_asmfile == 0 {
		output.Image = libc.GoString(uintptr(unsafe.Pointer(&binfname[0])))
	}
	return output, nil
}

type compilerJump struct {
	target uintptr
	code   int32
}

func jump(target uintptr, code int32) {
	panic(compilerJump{target, code})
}

func catch(target uintptr, run func()) (code int32) {
	defer func() {
		if value := recover(); value != nil {
			event, ok := value.(compilerJump)
			if !ok || event.target != target {
				panic(value)
			}
			code = event.code
		}
	}()
	run()
	return 0
}

func assemble(tls *libc.TLS, fout, fin uintptr) (size int32) {
	target := uintptr(unsafe.Pointer(&compact_err))
	if catch(target, func() { size = assembleImage(tls, fout, fin) }) == 0 {
		return size
	}
	sc_compress = FALSE
	pc_resetbin(tls, fout, 0)
	pc_resetasm(tls, fin)
	error1(tls, 232, 0)
	return assembleImage(tls, fout, fin)
}
