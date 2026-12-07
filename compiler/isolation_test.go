package compiler_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func TestParallelVirtualInvocations(t *testing.T) {
	stamp := time.Unix(1_704_164_645, 0).UTC()
	for i := range 16 {
		req := compiler.Request{
			SourcePath: "src/plugin.sma",
			FS: fstest.MapFS{
				"src/plugin.sma": {Data: []byte("#include <common>\npublic result() {\nnew unused;\nretain(__TIME__);\nreturn VALUE + REQUEST;\n}\n")},
			},
			SDK: fstest.MapFS{
				"common.inc": {Data: fmt.Appendf(nil, "native retain(const text[]);\n#define VALUE %d\n", i)},
			},
			Defines: map[string]int32{"REQUEST": int32(i * 5)},
			Debug:   compiler.DebugSymbols, Timestamp: &stamp,
			Compact: i%2 == 0, WarningsAsErrors: i%4 == 2,
		}
		if i%4 == 1 {
			req.Output = compiler.Assembly
		}
		expected, err := compiler.Compile(context.Background(), req)
		if req.WarningsAsErrors {
			if !errors.Is(err, compiler.ErrCompilationFailed) || expected.Artifact != nil {
				t.Fatalf("seed %d: unexpected failure state %+v: %v", i, expected, err)
			}
		} else if err != nil || expected.Artifact == nil {
			t.Fatalf("seed %d: expected artifact, got %+v: %v", i, expected, err)
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			for range 3 {
				actual, err := compiler.Compile(context.Background(), req)
				if err != nil && !errors.Is(err, compiler.ErrCompilationFailed) {
					t.Fatalf("compile: %v", err)
				}
				if req.WarningsAsErrors != errors.Is(err, compiler.ErrCompilationFailed) {
					t.Fatalf("unexpected compiler acceptance: error %v", err)
				}
				if !reflect.DeepEqual(expected, actual) {
					t.Fatalf("invocation differs from serial result: expected diagnostics %+v, got %+v", expected.Diagnostics, actual.Diagnostics)
				}
			}
		})
	}
}

func TestCompileParallelRequiresVirtualInputs(t *testing.T) {
	got, err := compiler.CompileParallel(t.Context(), compiler.Request{SourcePath: "plugin.sma"})
	if !errors.Is(err, compiler.ErrInvalidRequest) || got.Artifact != nil {
		t.Fatalf("parallel call with host input: artifact %v, error %v", got.Artifact, err)
	}
}
