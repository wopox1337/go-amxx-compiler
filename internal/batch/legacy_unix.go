//go:build !windows

package batch

import "context"

func (l Legacy) Run(ctx context.Context, sources []string) int {
	return l.runUnix(ctx, sources)
}
