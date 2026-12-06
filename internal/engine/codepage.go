package engine

import (
	"encoding/binary"
	"strings"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// parseCodepageEntry implements the two scanf %i conversions in a Pawn
// codepage mapping row. The count preserves single-field DBCS lead entries.
func parseCodepageEntry(text string) (first, second uint32, count int32) {
	text = strings.TrimLeft(text, " \t\r\n\v\f")
	if text == "" {
		return 0, 0, -1 // scanf reports EOF when no conversion can begin.
	}
	first, rest, ok := readCodepageInt(text)
	if !ok {
		return 0, 0, 0
	}
	second, _, ok = readCodepageInt(rest)
	if !ok {
		return first, 0, 1
	}
	return first, second, 2
}

func readCodepageInt(text string) (uint32, string, bool) {
	text = strings.TrimLeft(text, " \t\r\n\v\f")
	negative := strings.HasPrefix(text, "-")
	if negative || strings.HasPrefix(text, "+") {
		text = text[1:]
	}
	var base, value uint32 = 10, 0
	var matched bool
	if strings.HasPrefix(text, "0") {
		base = 8
		if len(text) > 1 && (text[1] == 'x' || text[1] == 'X') {
			base, matched, text = 16, true, text[2:]
		}
	}
	for len(text) != 0 {
		c := text[0]
		var digit uint32
		switch {
		case '0' <= c && c <= '9':
			digit = uint32(c - '0')
		case 'A' <= c && c <= 'F':
			digit = uint32(c - 'A' + 10)
		case 'a' <= c && c <= 'f':
			digit = uint32(c - 'a' + 10)
		default:
			digit = base
		}
		if digit >= base {
			break
		}
		value, matched, text = value*base+digit, true, text[1:]
	}
	if negative {
		value = -value
	}
	return value, text, matched
}

// The Darwin and Windows C runtime ports lack scanf %i support. Leave an
// unassigned second cell untouched so the caller's DBCS lead marker survives.
func scanCompilerCodepageEntry(ptr, index, value uintptr) int32 {
	first, second, count := parseCodepageEntry(libc.GoString(ptr))
	if count >= 1 {
		binary.LittleEndian.PutUint32(libc.GoBytes(index, 4), first)
	}
	if count == 2 {
		binary.LittleEndian.PutUint32(libc.GoBytes(value, 4), second)
	}
	return count
}
