package driver

import (
	"context"
	"fmt"
	"io"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

// Worker runs a single batch job. The engine's artifact and status determine
// success for all three output modes.
func Worker(argv []string, stdout io.Writer) int {
	out := console.TextWriter{Writer: stdout}
	argv, options, err := reproducibilityArguments(argv)
	if err != nil {
		fmt.Fprintln(out, err)
		return 2
	}
	result, err := engine.CompileReproducibleContext(context.Background(), argv, stdout, nil, engine.DefaultLimits(), options)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	if result.Code > 1 || result.Path == "" {
		return 1
	}
	if result.Kind == engine.Image {
		if err := publishImage(result.Path); err != nil {
			fmt.Fprintln(out, err)
			return 1
		}
	}
	return 0
}
