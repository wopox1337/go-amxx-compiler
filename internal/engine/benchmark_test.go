package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkCompileDebug(b *testing.B) {
	for _, functions := range []int{32, 512} {
		b.Run(fmt.Sprintf("%dFunctions", functions), func(b *testing.B) {
			dir := b.TempDir()
			source := filepath.Join(dir, "plugin.sma")
			output := filepath.Join(dir, "plugin.amx")
			var code strings.Builder
			for i := range functions {
				fmt.Fprintf(&code, "public calc%d(value) {\n", i)
				for j := range 12 {
					fmt.Fprintf(&code, "    value += %d;\n", i+j+1)
				}
				code.WriteString("    return value;\n}\n")
			}
			if err := os.WriteFile(source, []byte(code.String()), 0o600); err != nil {
				b.Fatal(err)
			}
			argv := []string{"amxxpc", source, "-o" + output, "-d2", "-v0"}
			b.ReportAllocs()
			b.SetBytes(int64(code.Len()))
			for b.Loop() {
				result, err := Compile(argv, io.Discard)
				if err != nil || result.Code != 0 || result.Kind != Image {
					b.Fatalf("compile debug fixture: %#v, %v", result, err)
				}
			}
		})
	}
}
