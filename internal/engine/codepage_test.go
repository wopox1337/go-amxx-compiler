package engine

import "testing"

func TestParseCodepageEntry(t *testing.T) {
	for _, tc := range []struct {
		row  string
		a, b uint32
		n    int32
	}{
		{"0x41 0x0041", 65, 65, 2},
		{"0x81 # lead", 129, 0, 1},
		{"0X8140\t+0x3000", 0x8140, 0x3000, 2},
		{" 017 31\r\n", 15, 31, 2},
		{"0X31 -010", 49, ^uint32(7), 2},
		{"0x81 -1", 129, ^uint32(0), 2},
		{"08 9", 0, 8, 2},
		{"1+2", 1, 2, 2},
		{"0x 0x1", 0, 1, 2},
		{"0xg", 0, 0, 1},
		{"123 junk 42", 123, 0, 1},
		{" \t", 0, 0, -1},
		{"-", 0, 0, 0},
		{"# comment", 0, 0, 0},
	} {
		a, b, n := parseCodepageEntry(tc.row)
		if a != tc.a || b != tc.b || n != tc.n {
			t.Errorf("%q: got %d,%d (%d), want %d,%d (%d)", tc.row, a, b, n, tc.a, tc.b, tc.n)
		}
	}
}
