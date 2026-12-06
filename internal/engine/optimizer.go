package engine

import "unsafe"

// matchesOpcodePrefix checks the first literal byte that matchsequence would
// compare. Patterns that begin with an operand or another special character
// still use the full matcher.
func matchesOpcodePrefix(start, end, pattern uintptr) bool {
	first := *(*byte)(unsafe.Pointer(pattern))
	if first < 'a' || first > 'z' {
		return true
	}
	for start < end {
		value := *(*byte)(unsafe.Pointer(start))
		if value != ' ' && value != '\t' {
			return value|0x20 == first // Fold ASCII uppercase like matchsequence.
		}
		start++
	}
	return false
}
