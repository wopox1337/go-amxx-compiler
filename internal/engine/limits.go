package engine

import (
	"context"
	"fmt"
	"unsafe"
)

// Limits bounds work at compiler callbacks; a zero value for each field
// disables that limit. It does not sandbox file access or bound all CPU work.
type Limits struct {
	SourceBytes int64 // bytes per opened source
	InputBytes  int64 // cumulative bytes across opened sources, including reopens
	SourceReads int64 // source reads across all parser passes
	OutputBytes int64 // bytes per temporary source, assembly or raw AMX stream
}

// DefaultLimits leaves ample headroom for normal projects while bounding
// source loading, repeated reads and output growth.
func DefaultLimits() Limits {
	return Limits{SourceBytes: 64 << 20, InputBytes: 256 << 20, SourceReads: 2_000_000, OutputBytes: 128 << 20}
}

type limitState struct {
	ctx        context.Context
	limits     Limits
	inputBytes int64
	reads      int64
	err        error
}

// checkpoint is called only inside the translated compiler's existing fatal
// error boundary, so an abort runs the compiler's ordinary cleanup.
func (tls *compilerContext) checkpoint() {
	if err := tls.resources.ctx.Err(); err != nil {
		tls.abortCompile(err)
	}
}

func (tls *compilerContext) abortCompile(err error) {
	tls.resources.err = err
	tls.state.errnum++
	jump(uintptr(unsafe.Pointer(&tls.state.errbuf)), 2)
}

func (tls *compilerContext) limitOutput(size int64) {
	tls.checkpoint()
	if max := tls.resources.limits.OutputBytes; max > 0 && size > max {
		tls.abortCompile(fmt.Errorf("compiler output exceeds %d bytes", max))
	}
}
