package batch

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestParallelResultsFollowPlanNotCompletion(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	releaseFirst := make(chan struct{})
	started := make(chan string, 3)
	finished := make(chan []ProcessResult, 1)
	jobs := []Job{{Source: "first"}, {Source: "second"}, {Source: "third"}}
	go func() {
		result, _ := buildParallel(ctx, jobs, 2, func(ctx context.Context, job Job) ProcessResult {
			started <- job.Source
			if job.Source == "first" {
				select {
				case <-releaseFirst:
				case <-ctx.Done():
					return ProcessResult{Err: ctx.Err()}
				}
			}
			return ProcessResult{Stdout: job.Source}
		})
		finished <- result
	}()
	for i := 0; i < len(jobs); i++ {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("second worker did not progress while first was blocked")
		}
	}
	close(releaseFirst)
	select {
	case got := <-finished:
		want := []ProcessResult{{Stdout: "first"}, {Stdout: "second"}, {Stdout: "third"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestParallelCancellationWithFullPool(t *testing.T) {
	deadline, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(deadline)
	defer cancel()
	started := make(chan string, 4)
	finished := make(chan []ProcessResult, 1)
	jobs := []Job{{Source: "first"}, {Source: "second"}, {Source: "third"}, {Source: "fourth"}}
	go func() {
		result, _ := buildParallel(ctx, jobs, 2, func(ctx context.Context, job Job) ProcessResult {
			started <- job.Source
			<-ctx.Done()
			return ProcessResult{Err: ctx.Err()}
		})
		finished <- result
	}()
	for range 2 {
		select {
		case <-started:
		case <-deadline.Done():
			t.Fatal("did not start two concurrent workers")
		}
	}
	cancel()
	select {
	case got := <-finished:
		if len(got) != len(jobs) {
			t.Fatalf("got %d results for %d jobs", len(got), len(jobs))
		}
		for i, r := range got {
			if !errors.Is(r.Err, context.Canceled) {
				t.Fatalf("job %d error: %v", i, r.Err)
			}
		}
	case <-deadline.Done():
		t.Fatal(deadline.Err())
	}
	select {
	case name := <-started:
		t.Fatalf("excess job entered: %s", name)
	default:
	}
}
