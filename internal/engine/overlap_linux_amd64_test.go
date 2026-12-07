package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEngineRequestsOverlapWithPrivateVirtualSources(t *testing.T) {
	// Test the translated Linux/amd64 backend itself: public calls still
	// hold the slot and cannot prove that two cores were active at once.
	type result struct {
		output Output
		log    string
		diags  []Diagnostic
		err    error
	}
	type build struct {
		value    int
		assembly bool
	}
	run := func(ctx context.Context, b build, rendezvous func(context.Context) error, overlap bool) result {
		files := map[string]string{
			"plugin.sma": "#include \"common.inc\"\npublic result() {\n    new unused;\n    return TEST_VALUE * 2;\n}\n",
			"common.inc": fmt.Sprintf("#define TEST_VALUE %d\n", b.value),
		}
		enter := rendezvous
		open := SourceOpener(func(ctx context.Context, name string) (io.ReadCloser, int64, error) {
			source, ok := files[name]
			if !ok {
				return nil, 0, os.ErrNotExist
			}
			if name == "plugin.sma" && enter != nil {
				gate := enter
				enter = nil
				if err := gate(ctx); err != nil {
					return nil, 0, err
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
		output, err := compile(ctx, args, &log, report, DefaultLimits(), Reproducibility{}, open, true)
		return result{output, log.String(), diags, err}
	}

	builds := []build{{17, false}, {88, true}}
	var expected []result
	for _, b := range builds {
		r := run(t.Context(), b, nil, false)
		if r.err != nil || len(r.output.Data) == 0 || len(r.diags) == 0 {
			t.Fatalf("invalid serial baseline for %+v: code %d, err %v, output %q", b, r.output.Code, r.err, r.log)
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
