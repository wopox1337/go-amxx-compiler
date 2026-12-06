package driver

import (
	"fmt"
	"io"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

// Worker runs a single batch job. The engine's artifact and status determine
// success for all three output modes.
func Worker(argv []string, stdout io.Writer) int {
	out := console.TextWriter{Writer: stdout}
	result, err := engine.Compile(argv, stdout)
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
