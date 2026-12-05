package engine

import "testing"

func TestSourceReadLineConsumesCRLFAtChunkBoundary(t *testing.T) {
	source := sourceFile{data: []byte("abc\r\nnext\nend")}
	var chunk [4]byte
	for _, want := range []string{"abc\r", "next", "\n", "end", ""} {
		n := source.readLine(chunk[:])
		if got := string(chunk[:n]); got != want {
			t.Fatalf("read line chunk %q, want %q", got, want)
		}
	}
}
