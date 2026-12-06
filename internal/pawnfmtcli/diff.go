package pawnfmtcli

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

func displayName(name string) string {
	if name == "" || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return strconv.Quote(name)
	}
	return name
}

// Diff can compare lines directly: pawnfmt never inserts or removes lines.
// Retain CRLF as data, and mark missing final LF as standard unified diff does.
func writeDiff(w io.Writer, name string, original, formatted []byte) error {
	old := splitLines(original)
	new := splitLines(formatted)
	if len(old) != len(new) {
		return fmt.Errorf("formatter unexpectedly changed the line count")
	}
	const context = 3
	var edits []int
	for i, line := range old {
		if !bytes.Equal(line, new[i]) {
			edits = append(edits, i)
		}
	}
	if len(edits) == 0 {
		return nil
	}
	var patch bytes.Buffer
	fmt.Fprintf(&patch, "--- %[1]s\n+++ %[1]s\n", displayName(name))
	for i := 0; i < len(edits); {
		first := max(0, edits[i]-context)
		last := min(len(old), edits[i]+context+1)
		j := i + 1
		for j < len(edits) && edits[j]-context <= last {
			last = min(len(old), edits[j]+context+1)
			j++
		}
		fmt.Fprintf(&patch, "@@ -%[1]d,%[2]d +%[1]d,%[2]d @@\n", first+1, last-first)
		for line, k := first, i; line < last; {
			if k == j || edits[k] != line {
				appendDiffLine(&patch, ' ', old[line])
				line++
				continue
			}
			// Emit deletions first and additions second for adjacent changes.
			end := line + 1
			for k++; k < j && edits[k] == end; k++ {
				end++
			}
			for n := line; n < end; n++ {
				appendDiffLine(&patch, '-', old[n])
			}
			for n := line; n < end; n++ {
				appendDiffLine(&patch, '+', new[n])
			}
			line = end
		}
		i = j
	}
	_, err := io.Copy(w, &patch)
	return err
}

func splitLines(data []byte) [][]byte {
	lines := bytes.SplitAfter(data, []byte{'\n'})
	if len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func appendDiffLine(w *bytes.Buffer, marker byte, line []byte) {
	w.WriteByte(marker)
	w.Write(line)
	if len(line) > 0 && line[len(line)-1] != '\n' {
		w.WriteString("\n\\ No newline at end of file\n")
	}
}
