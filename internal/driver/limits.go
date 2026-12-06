package driver

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

func limitArguments(args []string) ([]string, engine.Limits, time.Duration, error) {
	limits := engine.DefaultLimits()
	var timeout time.Duration
	pawnArgs := make([]string, 0, len(args))
	for i, arg := range args {
		name, raw, hasValue := strings.Cut(arg, "=")
		if i == 0 {
			pawnArgs = append(pawnArgs, arg)
			continue
		}
		var field *int64
		switch name {
		case "--max-source-bytes":
			field = &limits.SourceBytes
		case "--max-input-bytes":
			field = &limits.InputBytes
		case "--max-source-reads":
			field = &limits.SourceReads
		case "--max-output-bytes":
			field = &limits.OutputBytes
		case "--timeout":
			value, err := time.ParseDuration(raw)
			if !hasValue || err != nil || value < 0 {
				return nil, limits, 0, fmt.Errorf("%s requires a non-negative duration, e.g. --timeout=10s", name)
			}
			timeout = value
			continue
		default:
			pawnArgs = append(pawnArgs, arg)
			continue
		}
		value, err := strconv.ParseInt(raw, 10, 64)
		if !hasValue || err != nil || value < 0 {
			return nil, limits, 0, fmt.Errorf("%s requires a non-negative integer", name)
		}
		*field = value
	}
	return pawnArgs, limits, timeout, nil
}
