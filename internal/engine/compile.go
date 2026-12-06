// Package engine connects the translated Pawn compiler to the Go driver.
package engine

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"unsafe"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// Artifact describes the file produced by the engine before AMXX packaging.
type Artifact uint8

const (
	NoArtifact Artifact = iota
	Image
	Assembly
	Listing
)

// Output reports the engine status and a successful invocation's artifact.
type Output struct {
	Code int
	Kind Artifact
	Path string
}

type compilerFiles struct {
	assembly   *assemblyStream
	binary     *binaryStream
	sources    map[uintptr]*sourceFile
	nextSource uintptr
}

type compilerContext struct {
	*libc.TLS
	state       coreState
	files       compilerFiles
	diagnostics io.Writer
	debug       amxx.DebugInfo

	// Used by the Windows compatibility callbacks.
	responseToken   uintptr
	temporarySource string
}

// Some libc functions used by the translated engine retain process state.
var compileMu sync.Mutex

// Compile runs the Pawn compiler with argv including its program name.
func Compile(argv []string, diagnostics io.Writer) (Output, error) {
	if len(argv) == 0 {
		return Output{}, errors.New("missing compiler program name")
	}
	if diagnostics == nil {
		diagnostics = io.Discard
	}
	compileMu.Lock()
	defer compileMu.Unlock()
	tls := &compilerContext{
		TLS:         libc.NewTLS(),
		state:       initialCoreState(),
		diagnostics: diagnostics,
		files:       compilerFiles{sources: make(map[uintptr]*sourceFile)},
	}
	defer tls.Close()
	defer func() {
		for handle := range tls.files.sources {
			pc_closesrc(tls, handle)
		}
		if tls.files.binary != nil {
			pc_closebin(tls, binaryHandle, 1)
		}
		if tls.temporarySource != "" {
			_ = os.Remove(tls.temporarySource)
		}
	}()
	argvBytes := (len(argv) + 1) * int(unsafe.Sizeof(uintptr(0)))
	argvAddress := libc.Xcalloc(tls.TLS, 1, size_t(argvBytes))
	if argvAddress == 0 {
		return Output{}, fmt.Errorf("allocate compiler argument vector")
	}
	defer libc.Xfree(tls.TLS, argvAddress)
	pointers := unsafe.Slice((*uintptr)(__ccgo_ptr(argvAddress)), len(argv)+1)
	for i, arg := range argv {
		value, err := libc.CString(arg)
		if err != nil {
			return Output{}, fmt.Errorf("allocate compiler argument: %w", err)
		}
		pointers[i] = value
		defer libc.Xfree(tls.TLS, value)
	}

	output := Output{Code: int(pc_compile(tls, int32(len(argv)), argvAddress))}
	if output.Code > 1 {
		return output, nil
	}
	switch {
	case tls.state.sc_listing != 0:
		output.Kind = Listing
	case tls.state.sc_asmfile != 0:
		output.Kind = Assembly
	default:
		output.Kind = Image
		output.Path = libc.GoString(uintptr(unsafe.Pointer(&tls.state.binfname[0])))
		return output, nil
	}
	output.Path = libc.GoString(uintptr(unsafe.Pointer(&tls.state.outfname[0])))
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

func assemble(tls *compilerContext, fout, fin uintptr) (size int32) {
	target := uintptr(unsafe.Pointer(&tls.state.compact_err))
	if catch(target, func() { size = assembleImage(tls, fout, fin) }) == 0 {
		return size
	}
	tls.state.sc_compress = FALSE
	pc_resetbin(tls, fout, 0)
	pc_resetasm(tls, fin)
	error1(tls, 232, 0)
	return assembleImage(tls, fout, fin)
}
