package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Exercise normal preprocessing and parsing combinations. Each case is a
// small ordinary plugin or one with a common syntax/semantic mistake.
func FuzzCompileOrdinaryGrammar(f *testing.F) {
	for kind := range uint8(6) {
		f.Add(kind, uint16(12), true)
		f.Add(kind, uint16(13), false)
	}
	f.Fuzz(func(t *testing.T, shape uint8, value uint16, crlf bool) {
		lines := []string{
			"#if !defined NUMBER",
			fmt.Sprintf("#define NUMBER %d", value%1_000),
			"#endif",
		}
		cases := []struct {
			statements []string
			valid      bool
		}{
			{[]string{"return NUMBER;"}, true},
			{[]string{"if (NUMBER > 1) {", "    return NUMBER - 1;", "}", "return NUMBER + 1;"}, true},
			{[]string{"new total = NUMBER;", "for (new i = 0; i < 3; i++) {", "    total += i;", "}", "return total;"}, true},
			{[]string{"return NOT_DECLARED;"}, false},
			{[]string{"return (NUMBER + );"}, false},
			{[]string{"new total; new total;", "return total;"}, false},
		}
		current := cases[int(shape)%len(cases)]
		lines = append(lines, "public run() {")
		lines = append(lines, current.statements...)
		lines = append(lines, "}")

		dir := t.TempDir()
		path := filepath.Join(dir, "ordinary.sma")
		var source []byte
		for _, line := range lines {
			source = append(source, line...)
			if crlf {
				source = append(source, '\r')
			}
			source = append(source, '\n')
		}
		if err := os.WriteFile(path, source, 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		out, err := CompileContext(ctx, []string{"amxxpc", path, "-o" + filepath.Join(dir, "ordinary.amx")}, nil, nil, DefaultLimits())
		if err != nil {
			t.Fatal(err)
		}
		if ok := out.Code <= 1 && out.Path != ""; ok != current.valid {
			t.Fatalf("compile of ordinary grammar case %d: %+v", shape, out)
		}
	})
}
