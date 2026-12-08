package compiler_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

func logicalCodeBytes(t *testing.T, data []byte) uint32 {
	t.Helper()
	header := binary.LittleEndian
	reader, err := zlib.NewReader(bytes.NewReader(data[header.Uint32(data[20:24]):]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var image [20]byte
	if _, err := io.ReadFull(reader, image[:]); err != nil {
		t.Fatal(err)
	}
	return header.Uint32(image[16:20]) - header.Uint32(image[12:16])
}

func TestCompileExperimental(t *testing.T) {
	source, err := os.ReadFile("../internal/compat/testdata/benchmark/workloads.sma")
	if err != nil {
		t.Fatal(err)
	}
	request := func(code []byte, debug compiler.DebugLevel, compact bool) compiler.Request {
		return compiler.Request{SourcePath: "workloads.sma", Debug: debug, Compact: compact,
			FS: fstest.MapFS{"workloads.sma": {Data: code}}}
	}
	for _, tc := range []struct {
		name  string
		req   compiler.Request
		bytes int
	}{
		{"plain", request(source, compiler.DebugNone, false), 32},
		{"debug", request(source, compiler.DebugSymbols, false), 0},
		{"default-debug", request(source, compiler.DebugDefault, false), 0},
		{"compact", request(source, compiler.DebugNone, true), 0},
		{"no-candidate", request([]byte("public value() { return 7; }\n"), compiler.DebugNone, false), 0},
		{"raw-emission", request(bytes.Replace(source, []byte("    new value = 17;"), []byte("#emit const.pri 17\n    new value = 17;"), 1), compiler.DebugNone, false), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			baseline, err := compiler.Compile(t.Context(), tc.req)
			if err != nil || baseline.Artifact == nil {
				t.Fatalf("ordinary compile: %v %+v", err, baseline)
			}
			result, report, err := compiler.CompileExperimental(t.Context(), tc.req, compiler.PruneReturnJumps)
			if err != nil || result.Artifact == nil {
				t.Fatalf("experimental compile: %v %+v", err, result)
			}
			if report.LogicalCodeBytesRemoved != tc.bytes ||
				result.Artifact.Name != baseline.Artifact.Name || result.Artifact.Kind != baseline.Artifact.Kind ||
				result.ExitCode != baseline.ExitCode || result.Output != baseline.Output || !reflect.DeepEqual(result.Diagnostics, baseline.Diagnostics) {
				t.Fatalf("wrong report or ordinary compiler metadata: %+v", report)
			}
			if tc.bytes == 0 {
				if report.Status != compiler.OptimizationUnchanged || !bytes.Equal(result.Artifact.Bytes, baseline.Artifact.Bytes) {
					t.Fatalf("fallback should be byte-identical: %+v", report)
				}
			} else {
				if report.Status != compiler.OptimizationApplied ||
					logicalCodeBytes(t, baseline.Artifact.Bytes)-logicalCodeBytes(t, result.Artifact.Bytes) != uint32(tc.bytes) {
					t.Fatalf("opt-in did not change artifact: %+v", report)
				}
				again, err := compiler.Compile(t.Context(), tc.req)
				if err != nil || !reflect.DeepEqual(again, baseline) {
					t.Fatal("experimental output leaked into ordinary compile")
				}
			}
		})
	}
}

func TestCompileExperimentalRejectsOtherModes(t *testing.T) {
	valid := compiler.Request{SourcePath: "main.sma", FS: fstest.MapFS{"main.sma": {Data: []byte("public result() { return 1; }")}}}
	assembly := valid
	assembly.Output = compiler.Assembly
	listing := valid
	listing.Output = compiler.Listing
	for _, tc := range []struct {
		req  compiler.Request
		pass compiler.Optimization
	}{
		{compiler.Request{SourcePath: "main.sma"}, compiler.PruneReturnJumps},
		{assembly, compiler.PruneReturnJumps},
		{listing, compiler.PruneReturnJumps},
		{valid, 0}, {valid, 255},
	} {
		result, report, err := compiler.CompileExperimental(t.Context(), tc.req, tc.pass)
		if !errors.Is(err, compiler.ErrInvalidRequest) || result.Artifact != nil || report != (compiler.OptimizationReport{}) {
			t.Fatalf("expected rejected request with no report: %+v %+v %v", result, report, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cancelled, cancelledReport, cancelErr := compiler.CompileExperimental(ctx, valid, compiler.PruneReturnJumps)
	if !errors.Is(cancelErr, context.Canceled) || cancelled.Artifact != nil || cancelledReport != (compiler.OptimizationReport{}) {
		t.Fatalf("cancelled compile returned an artifact or report: %+v %+v %v", cancelled, cancelledReport, cancelErr)
	}
	valid.FS = fstest.MapFS{"main.sma": {Data: []byte("public result() { return DOES_NOT_EXIST; }")}}
	result, report, err := compiler.CompileExperimental(t.Context(), valid, compiler.PruneReturnJumps)
	if !errors.Is(err, compiler.ErrCompilationFailed) || result.Artifact != nil || len(result.Diagnostics) == 0 || report != (compiler.OptimizationReport{}) {
		t.Fatalf("expected ordinary diagnostics and no report: %+v %+v %v", result, report, err)
	}
}
