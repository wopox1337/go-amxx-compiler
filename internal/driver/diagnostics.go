package driver

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

func diagnosticArguments(args []string) ([]string, string, error) {
	format := "legacy"
	pawnArgs := make([]string, 0, len(args))
	for i, arg := range args {
		if i > 0 {
			if value, found := strings.CutPrefix(arg, "--diagnostics="); found {
				switch value {
				case "legacy", "rich", "json":
					format = value
				default:
					return nil, "", fmt.Errorf("unknown diagnostics format %q; expected legacy, rich, or json", value)
				}
				continue
			}
		}
		pawnArgs = append(pawnArgs, arg)
	}
	return pawnArgs, format, nil
}

func jsonDiagnostics(output io.Writer) func(engine.Diagnostic) {
	encoder := json.NewEncoder(output)
	return func(d engine.Diagnostic) {
		record := struct {
			engine.Diagnostic
			Help string `json:"help,omitempty"`
		}{d, diagnosticHelp[d.Code]}
		_ = encoder.Encode(record)
	}
}

func richDiagnostics(output io.Writer) func(engine.Diagnostic) {
	sources := make(map[string][]string)
	return func(d engine.Diagnostic) {
		if d.File != "" {
			fmt.Fprint(output, d.File)
			if d.Line > 0 {
				fmt.Fprintf(output, ":%d", d.Line)
			}
			if d.EndLine > d.Line {
				fmt.Fprintf(output, "-%d", d.EndLine)
			}
			fmt.Fprint(output, ": ")
		}
		fmt.Fprintf(output, "%s %03d: %s\n", d.Severity, d.Code, d.Message)

		line := max(d.Line, d.EndLine)
		if d.File != "" && line > 0 {
			name := d.ReadPath
			if name == "" {
				name = d.File
			}
			lines, cached := sources[name]
			if !cached {
				if contents, err := os.ReadFile(name); err == nil {
					lines = strings.Split(string(contents), "\n")
				}
				sources[name] = lines
			}
			if line <= len(lines) {
				fmt.Fprintf(output, "  %d | %s\n", line, strings.TrimSuffix(lines[line-1], "\r"))
			}
		}
		if hint := diagnosticHelp[d.Code]; hint != "" {
			fmt.Fprintf(output, "  help: %s\n", hint)
		}
	}
}

var diagnosticHelp = map[int]string{
	1:   "Check this line and the previous line for a missing separator or closing delimiter.",
	17:  "Check the spelling and scope of this name. If an include declares it, add the corresponding #include.",
	21:  "Find the earlier declaration and rename or remove the duplicate.",
	89:  "Use push, pop, disable <warning number>, or enable <warning number>.",
	100: "Check the filename and letter case. Use -i<path> to add an include directory.",
	203: "Remove the declaration if it is unnecessary, or use the symbol where it is needed.",
	204: "Read the assigned value before replacing it, or remove the unnecessary assignment.",
	213: "Compare the tags in the declaration and expression. For a call, inspect the parameter tags in its .inc file.",
	217: "Use consistent indentation at this nesting level and check that the braces match.",
}
