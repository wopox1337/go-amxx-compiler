package compiler_test

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

type gatedSource struct {
	fs.FS
	ctx     context.Context
	enter   chan<- string
	proceed <-chan struct{}
	label   string
	once    sync.Once
}

func (f *gatedSource) Open(name string) (fs.File, error) {
	if name == "plugin.sma" {
		f.once.Do(func() {
			f.enter <- f.label
			select {
			case <-f.proceed:
			case <-f.ctx.Done():
			}
		})
	}
	return f.FS.Open(name)
}

func TestCompileParallelBoundsAndCancelsQueuedRequest(t *testing.T) {
	stamp := time.Unix(1_704_164_645, 0).UTC()
	reqs := []compiler.Request{
		{SourcePath: "plugin.sma", FS: fstest.MapFS{"plugin.sma": {Data: []byte("public result() { return 12; }\n")}}, Debug: compiler.DebugSymbols, Timestamp: &stamp},
		{SourcePath: "plugin.sma", FS: fstest.MapFS{"plugin.sma": {Data: []byte("public result() { return 25; }\n")}}, Debug: compiler.DebugSymbols, Timestamp: &stamp},
	}
	expected := make([]compiler.Result, len(reqs))
	for i, req := range reqs {
		var err error
		expected[i], err = compiler.Compile(t.Context(), req)
		if err != nil || expected[i].Artifact == nil {
			t.Fatalf("serial build %d: %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	entered := make(chan string, 3)
	proceed := make(chan struct{})
	type response struct {
		result compiler.Result
		err    error
	}
	results := make([]chan response, len(reqs))
	start := func(i int) {
		req := reqs[i]
		req.FS = &gatedSource{FS: req.FS, ctx: ctx, enter: entered, proceed: proceed, label: string(rune('A' + i))}
		results[i] = make(chan response, 1)
		go func() {
			result, err := compiler.CompileParallel(ctx, req)
			results[i] <- response{result, err}
		}()
	}
	expectEntry := func(label string) {
		t.Helper()
		select {
		case got := <-entered:
			if got != label {
				t.Fatalf("got entry %s, expected %s", got, label)
			}
		case <-ctx.Done():
			t.Fatalf("request %s did not enter the compiler: %v", label, ctx.Err())
		}
	}
	expectQueued := func(label string, compile func(context.Context, compiler.Request) (compiler.Result, error)) {
		t.Helper()
		wait, cancelQueued := context.WithTimeout(ctx, 60*time.Millisecond)
		defer cancelQueued()
		blocked := reqs[0]
		blocked.FS = &gatedSource{FS: blocked.FS, ctx: wait, enter: entered, proceed: proceed, label: label}
		stopped, err := compile(wait, blocked)
		if !errors.Is(err, context.DeadlineExceeded) || stopped.Artifact != nil {
			t.Fatalf("%s request did not cancel: %v", label, err)
		}
		select {
		case got := <-entered:
			t.Fatalf("%s request entered while waiting: %s", label, got)
		default:
		}
	}
	start(0)
	expectEntry("A")
	expectQueued("exclusive", compiler.Compile)
	start(1)
	expectEntry("B")
	expectQueued("third", compiler.CompileParallel)
	close(proceed)
	for i, result := range results {
		select {
		case got := <-result:
			if got.err != nil || !reflect.DeepEqual(expected[i], got.result) {
				t.Fatalf("parallel result %d differs from serial: %v", i, got.err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
