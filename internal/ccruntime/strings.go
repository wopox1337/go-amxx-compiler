package ccruntime

import (
	"bytes"
	"math"
	"strconv"
	"strings"
)

func Xstrlen(_ *TLS, p uintptr) uint64 {
	var n uint64
	for *(*byte)(ptr(p + uintptr(n))) != 0 {
		n++
	}
	return n
}

func Xstrcpy(t *TLS, dst, src uintptr) uintptr {
	return Xmemcpy(t, dst, src, Xstrlen(t, src)+1)
}

func Xstrncpy(_ *TLS, dst, src uintptr, limit uint64) uintptr {
	data := GoBytes(dst, int(limit))
	for i := range data {
		data[i] = *(*byte)(ptr(src + uintptr(i)))
		if data[i] == 0 {
			clear(data[i+1:])
			break
		}
	}
	return dst
}

func Xstrdup(_ *TLS, s uintptr) uintptr {
	p, _ := CString(GoString(s))
	return p
}

func Xstrcat(t *TLS, dst, src uintptr) uintptr {
	Xstrcpy(t, dst+uintptr(Xstrlen(t, dst)), src)
	return dst
}

func Xstrncat(t *TLS, dst, src uintptr, n uint64) uintptr {
	end := dst + uintptr(Xstrlen(t, dst))
	for i := uint64(0); ; i++ {
		b := byte(0)
		if i < n {
			b = *(*byte)(ptr(src + uintptr(i)))
		}
		*(*byte)(ptr(end + uintptr(i))) = b
		if b == 0 {
			break
		}
	}
	return dst
}

func Xstrcmp(_ *TLS, a, b uintptr) int32 {
	return int32(strings.Compare(GoString(a), GoString(b)))
}

func Xstrncmp(_ *TLS, a, b uintptr, max uint64) int32 {
	for i := uintptr(0); uint64(i) < max; i++ {
		x, y := *(*byte)(ptr(a + i)), *(*byte)(ptr(b + i))
		if x != y || x == 0 {
			return int32(x) - int32(y)
		}
	}
	return 0
}

func Xtolower(_ *TLS, value int32) int32 {
	if value >= 'A' && value <= 'Z' {
		return value + 'a' - 'A'
	}
	return value
}

func Xstrcasecmp(t *TLS, a, b uintptr) int32 {
	for i := uintptr(0); ; i++ {
		x := Xtolower(t, int32(*(*byte)(ptr(a + i))))
		y := Xtolower(t, int32(*(*byte)(ptr(b + i))))
		if x != y || x == 0 {
			return x - y
		}
	}
}

func Xstrchr(t *TLS, s uintptr, c int32) uintptr {
	n := Xstrlen(t, s)
	if i := bytes.IndexByte(GoBytes(s, int(n)+1), byte(c)); i >= 0 {
		return s + uintptr(i)
	}
	return 0
}

func Xstrrchr(t *TLS, s uintptr, c int32) uintptr {
	n := Xstrlen(t, s)
	if i := bytes.LastIndexByte(GoBytes(s, int(n)+1), byte(c)); i >= 0 {
		return s + uintptr(i)
	}
	return 0
}

func Xatoi(t *TLS, s uintptr) int32 { return int32(Xstrtol(t, s, 0, 10)) }

func Xstrtol(_ *TLS, s, end uintptr, base int32) int64 {
	value, length := scanInteger(GoString(s), int(base))
	if end != 0 {
		*(*uintptr)(ptr(end)) = s + uintptr(length)
	}
	return value
}

func scanInteger(s string, base int) (int64, int) {
	trimmed := strings.TrimLeft(s, " \t\r\n\v\f")
	start := len(s) - len(trimmed)
	i := start
	var negative bool
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		negative = s[i] == '-'
		i++
	}
	if (base == 0 || base == 16) && len(s)-i >= 3 && s[i] == '0' && (s[i+1] == 'x' || s[i+1] == 'X') && digit(s[i+2]) < 16 {
		base = 16
		i += 2
	}
	if base == 0 {
		base = 10
		if i < len(s) && s[i] == '0' {
			base = 8
		}
	}
	first := i
	for i < len(s) && digit(s[i]) < base {
		i++
	}
	if i == first {
		return 0, 0
	}
	raw := s[first:i]
	if negative {
		raw = "-" + raw
	}
	value, err := strconv.ParseInt(raw, base, 64)
	if err != nil {
		if negative {
			return math.MinInt64, i
		}
		return math.MaxInt64, i
	}
	return value, i
}

func digit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	default:
		return 36
	}
}
