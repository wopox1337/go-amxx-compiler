package batch

import (
	"context"
	"fmt"
	"sync"
)

// MaxWorkers caps the number of isolated compiler subprocesses in a batch.
const MaxWorkers = 16

// BuildParallel processes a prevalidated plan and returns results in plan
// order. It never writes reporting output from worker goroutines.
func BuildParallel(ctx context.Context, jobs []Job, executable string, workers int) ([]ProcessResult, error) {
	return buildParallel(ctx, jobs, workers, func(ctx context.Context, job Job) ProcessResult {
		return job.Build(ctx, executable)
	})
}

func buildParallel(ctx context.Context, jobs []Job, workers int, build func(context.Context, Job) ProcessResult) ([]ProcessResult, error) {
	if workers < 1 || workers > MaxWorkers {
		return nil, fmt.Errorf("worker count must be between 1 and %d", MaxWorkers)
	}
	out := make([]ProcessResult, len(jobs))
	work := make(chan int)
	var group sync.WaitGroup
	for range min(workers, len(jobs)) {
		group.Go(func() {
			for i := range work {
				if err := ctx.Err(); err != nil {
					out[i].Err = err
					continue
				}
				out[i] = build(ctx, jobs[i])
			}
		})
	}
dispatch:
	for i := range jobs {
		if ctx.Err() != nil {
			for rest := i; rest < len(jobs); rest++ {
				out[rest].Err = ctx.Err()
			}
			break
		}
		select {
		case work <- i:
		case <-ctx.Done():
			for rest := i; rest < len(jobs); rest++ {
				out[rest].Err = ctx.Err()
			}
			break dispatch
		}
	}
	close(work)
	group.Wait()
	return out, nil
}
