package compiler

import (
	"context"
	"fmt"
)

// Optimization identifies an explicitly requested experimental pass. Its zero
// value is not a pass; use Compile for ordinary compilation.
type Optimization uint8

const (
	// PruneReturnJumps removes eligible unreferenced jumps after RETN from
	// proven plain AMX images. It does not promise a runtime speedup.
	PruneReturnJumps Optimization = iota + 1
)

// OptimizationStatus describes the resulting artifact, not compiler success.
type OptimizationStatus uint8

const (
	// OptimizationNotRun means no artifact was returned.
	OptimizationNotRun OptimizationStatus = iota
	// OptimizationUnchanged means the ordinary artifact was returned (no
	// eligible rewrite, unsupported image, or incompatible compiler options).
	OptimizationUnchanged
	// OptimizationApplied means the returned artifact contains the rewrite.
	OptimizationApplied
)

// OptimizationReport describes the pass outcome. Logical code bytes are counted
// before AMXX packaging; the change in compressed file size may differ.
type OptimizationReport struct {
	Status                  OptimizationStatus
	LogicalCodeBytesRemoved int
}

// CompileExperimental compiles a virtual AMXX request exclusively and optionally
// rewrites the resulting in-memory image using the selected pass. Host builds and
// assembly/listing outputs are not accepted. The initial pass only attempts plain
// DebugNone non-compact images and otherwise returns the ordinary artifact.
// This entry point does not use a shared build cache. Its API and supported
// image subset are experimental; Compile and CompileParallel are unchanged.
func CompileExperimental(ctx context.Context, req Request, optimization Optimization) (Result, OptimizationReport, error) {
	var report OptimizationReport
	if optimization != PruneReturnJumps {
		return Result{}, report, fmt.Errorf("%w: unknown experimental optimization", ErrInvalidRequest)
	}
	if req.FS == nil || (req.Output != "" && req.Output != AMXX) {
		return Result{}, report, fmt.Errorf("%w: experimental optimization requires virtual AMXX output", ErrInvalidRequest)
	}
	result, err := compile(ctx, req, false, &report)
	return result, report, err
}
