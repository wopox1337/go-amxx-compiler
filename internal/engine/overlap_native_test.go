//go:build linux || darwin || windows

package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEngineRequestsOverlapWithPrivateVirtualSources(t *testing.T) {
	// Test the translated native backend itself: public calls still
	// hold the slot and cannot prove that two cores were active at once.
	type result struct {
		output Output
		log    string
		diags  []Diagnostic
		err    error
	}
	type build struct {
		value     int
		assembly  bool
		invalid   bool
		cancelled bool
		limited   bool
	}
	run := func(ctx context.Context, b build, rendezvous func(context.Context) error, overlap bool) result {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		files := map[string]string{
			"plugin.sma": "#include \"common.inc\"\npublic result() {\n    new unused;\n    return TEST_VALUE * 2;\n}\n",
			"common.inc": fmt.Sprintf("#define TEST_VALUE %d\n", b.value),
		}
		if b.invalid {
			files["common.inc"] = "#define TEST_VALUE missing_fixture_constant\n"
		}
		enter := rendezvous
		open := SourceOpener(func(ctx context.Context, name string) (io.ReadCloser, int64, error) {
			name = path.Clean(strings.ReplaceAll(name, "\\", "/"))
			source, ok := files[name]
			if !ok {
				return nil, 0, os.ErrNotExist
			}
			if name == "plugin.sma" {
				if enter != nil {
					gate := enter
					enter = nil
					if err := gate(ctx); err != nil {
						return nil, 0, err
					}
				}
				if b.cancelled {
					cancel()
					return nil, 0, ctx.Err()
				}
			}
			return io.NopCloser(strings.NewReader(source)), int64(len(source)), nil
		})
		args := []string{"amxxpc", "plugin.sma", "-d2", "-oplugin"}
		if b.assembly {
			args = append(args, "-a")
		}
		var log bytes.Buffer
		var diags []Diagnostic
		report := func(d Diagnostic) { diags = append(diags, d) }
		compile := CompileWithSources
		if overlap {
			compile = compileRequest
		}
		limits := DefaultLimits()
		if b.limited {
			limits.SourceBytes = int64(len(files["plugin.sma"]) - 1)
		}
		output, err := compile(ctx, args, &log, report, limits, Reproducibility{}, open, true)
		return result{output, log.String(), diags, err}
	}

	builds := []build{
		{value: 17}, {value: 88, assembly: true}, {invalid: true},
		{cancelled: true}, {limited: true},
	}
	var expected []result
	for _, b := range builds {
		r := run(t.Context(), b, nil, false)
		if b.cancelled || b.limited {
			switch {
			case b.cancelled && !errors.Is(r.err, context.Canceled):
				t.Fatalf("cancelled fixture returned %v", r.err)
			case b.limited && (r.err == nil || !strings.Contains(r.err.Error(), "compiler source byte limit exceeded")):
				t.Fatalf("bounded fixture returned %v", r.err)
			case len(r.output.Data) != 0:
				t.Fatalf("interrupted fixture produced an artifact")
			}
			expected = append(expected, r)
			continue
		}
		if r.err != nil || len(r.diags) == 0 {
			t.Fatalf("invalid serial baseline for %+v: code %d, err %v, output %q", b, r.output.Code, r.err, r.log)
		}
		if b.invalid {
			if r.output.Code <= 1 || len(r.output.Data) != 0 || !slices.ContainsFunc(r.diags, func(d Diagnostic) bool {
				return d.Severity == "error" && strings.Contains(d.Message, "missing_fixture_constant")
			}) {
				t.Fatalf("invalid fixture must fail without an artifact: code %d, diagnostics %+v", r.output.Code, r.diags)
			}
		} else if r.output.Code > 1 || len(r.output.Data) == 0 {
			t.Fatalf("valid fixture must produce an artifact: code %d, output %q", r.output.Code, r.log)
		}
		expected = append(expected, r)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	inside := make(chan struct{}, len(builds))
	resume := make(chan struct{})
	gate := func(ctx context.Context) error {
		inside <- struct{}{}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-resume:
			return nil
		}
	}
	results := make([]chan result, len(builds))
	for i, b := range builds {
		results[i] = make(chan result, 1)
		go func(i int, b build) { results[i] <- run(ctx, b, gate, true) }(i, b)
	}
	for i := range builds {
		select {
		case <-inside:
		case <-ctx.Done():
			t.Fatalf("only %d translated requests reached the same source callback: %v", i, ctx.Err())
		}
	}
	close(resume)
	for i, result := range results {
		select {
		case actual := <-result:
			if !reflect.DeepEqual(expected[i], actual) {
				t.Fatalf("overlapping build %d differs from serial output: code %d, err %v, output %q", i, actual.output.Code, actual.err, actual.log)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
