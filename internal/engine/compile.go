// Package engine connects the translated Pawn compiler to the Go driver.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"unsafe"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
	"golang.org/x/sync/semaphore"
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
	Data []byte

	rawEmission             rawEmissionStatus
	dataAlignment           int
	logicalCodeBytesRemoved int
}

// LogicalCodeBytesRemoved is nonzero only after an explicitly opted-in
// pass rewrites the in-memory image.
func (out Output) LogicalCodeBytesRemoved() int {
	return out.logicalCodeBytesRemoved
}

// A private engine experiment, not part of the driver, cache identity,
// or system-wide compilation defaults.
type compilePass uint8

const (
	regularCompile compilePass = iota
	observeCompileLayout
	pruneReturnJumpsInMemory
)

type compilerFiles struct {
	assembly   *assemblyStream
	binary     *binaryStream
	sources    map[uintptr]*sourceFile
	nextSource uintptr
}

type compilerContext struct {
	*libc.TLS
	state           coreState
	files           compilerFiles
	auxiliary       auxiliaryInputs
	diagnostics     io.Writer
	report          func(Diagnostic)
	debug           amxx.DebugInfo
	warnings        warningPragmas
	resources       limitState
	reproducibility Reproducibility
	input           SourceOpener
	artifact        []byte
	ignoreConfig    bool
	observeRaw      bool
	sawRawEmission  bool
	imageAlignment  int
	workingDir      string
	driveDirs       map[string]string

	responseToken   uintptr
	temporarySource string
}

// Exclusive requests hold both permits, including legacy host calls. Only
// audited, explicitly opted-in virtual requests may share the gate.
const compilePermits = 2

var compileGate = semaphore.NewWeighted(compilePermits)

// Compile runs the Pawn compiler with argv including its program name.
func Compile(argv []string, diagnostics io.Writer) (Output, error) {
	return CompileWithDiagnostics(argv, diagnostics, nil)
}

// CompileWithDiagnostics sends numbered diagnostics to report. Other compiler
// output and unnumbered messages still go to output.
func CompileWithDiagnostics(argv []string, output io.Writer, report func(Diagnostic)) (Output, error) {
	return CompileContext(context.Background(), argv, output, report, DefaultLimits())
}

// CompileContext compiles with optional cancellation and resource limits.
// Cancellation is cooperative while the translated compiler is running.
func CompileContext(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits) (Output, error) {
	return CompileReproducibleContext(ctx, argv, output, report, limits, Reproducibility{})
}

// CompileReproducibleContext optionally controls embedded timestamps and paths.
func CompileReproducibleContext(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility) (Output, error) {
	return CompileWithSources(ctx, argv, output, report, limits, reproducibility, nil, false)
}

// CompileWithSources reads input exclusively through open and returns intermediate
// output in memory when open is non-nil. ignoreConfig disables ambient pawn.cfg.
func CompileWithSources(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool) (Output, error) {
	return compileScheduled(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig, compilePermits, regularCompile)
}

// CompileWithReturnJumpPruning is reserved for the typed experimental API.
// It keeps the exclusive gate and never prunes a host-backed build.
func CompileWithReturnJumpPruning(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool) (Output, error) {
	if open == nil || !ignoreConfig {
		return CompileWithSources(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig)
	}
	return compileScheduled(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig, compilePermits, pruneReturnJumpsInMemory)
}

// CompileWithParallelSources is reserved for the typed compiler API with its
// validated virtual arguments. Host and unsupported platforms use the gate
// exclusively; successful results use the same path as CompileWithSources.
func CompileWithParallelSources(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool) (Output, error) {
	permits := int64(compilePermits)
	if open != nil && ignoreConfig && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		permits = 1
	}
	return compileScheduled(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig, permits, regularCompile)
}

func compileScheduled(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool, permits int64, pass compilePass) (Output, error) {
	if len(argv) == 0 {
		return Output{}, errors.New("missing compiler program name")
	}
	if output == nil {
		output = io.Discard
	}
	if limits.SourceBytes < 0 || limits.InputBytes < 0 || limits.SourceReads < 0 || limits.OutputBytes < 0 {
		return Output{}, errors.New("compiler resource limits must not be negative")
	}
	if err := compileGate.Acquire(ctx, permits); err != nil {
		return Output{}, err
	}
	defer compileGate.Release(permits)
	if err := ctx.Err(); err != nil {
		return Output{}, err
	}
	return compileRequestWithPass(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig, pass)
}

// compileRequest assumes validated arguments and owns exactly one translated
// compiler invocation. Production callers enter through compileScheduled,
// ensuring legacy and host requests still exclude all other engine calls.
func compileRequest(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool) (Output, error) {
	return compileRequestWithPass(ctx, argv, output, report, limits, reproducibility, open, ignoreConfig, regularCompile)
}

func compileRequestWithPass(ctx context.Context, argv []string, output io.Writer, report func(Diagnostic), limits Limits, reproducibility Reproducibility, open SourceOpener, ignoreConfig bool, pass compilePass) (Output, error) {
	tls := &compilerContext{
		TLS:             libc.NewTLS(),
		state:           initialCoreState(),
		diagnostics:     output,
		report:          report,
		reproducibility: reproducibility,
		resources:       limitState{ctx: ctx, limits: limits},
		input:           open,
		ignoreConfig:    ignoreConfig || open != nil,
		observeRaw:      pass != regularCompile,
		files:           compilerFiles{sources: make(map[uintptr]*sourceFile)},
	}
	defer tls.Close()
	defer tls.auxiliary.closeAll()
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
		value, err := libc.CStringFor(tls.TLS, arg)
		if err != nil {
			return Output{}, fmt.Errorf("allocate compiler argument: %w", err)
		}
		pointers[i] = value
		defer libc.Xfree(tls.TLS, value)
	}

	result := Output{Code: int(pc_compile(tls, int32(len(argv)), argvAddress))}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if tls.resources.err != nil {
		return result, tls.resources.err
	}
	if result.Code > 1 {
		return result, nil
	}
	result.Data = tls.artifact
	if tls.observeRaw && tls.state.sc_listing == 0 {
		result.rawEmission = rawEmissionAbsent
		if tls.sawRawEmission {
			result.rawEmission = rawEmissionPresent
		}
	}
	switch {
	case tls.state.sc_listing != 0:
		result.Kind = Listing
	case tls.state.sc_asmfile != 0:
		result.Kind = Assembly
	default:
		result.Kind = Image
		result.dataAlignment = tls.imageAlignment
		if pass == pruneReturnJumpsInMemory && open != nil {
			if reduced, changed := pruneReturnJumps(result.Data, result.rawEmission, result.dataAlignment); changed {
				result.logicalCodeBytesRemoved = len(result.Data) - len(reduced)
				result.Data = reduced
			}
			if err := ctx.Err(); err != nil {
				return Output{Code: result.Code}, err
			}
		}
		result.Path = tls.hostPath(libc.GoString(uintptr(unsafe.Pointer(&tls.state.binfname[0]))))
		return result, nil
	}
	result.Path = tls.hostPath(libc.GoString(uintptr(unsafe.Pointer(&tls.state.outfname[0]))))
	return result, nil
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
	if tls.observeRaw {
		// Record the actual option state at assembly, after config and
		// argument processing. The image header does not encode -A.
		tls.imageAlignment = int(tls.state.sc_dataalign)
	}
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
