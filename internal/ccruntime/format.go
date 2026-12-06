package ccruntime

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unsafe"
)

type assertionError struct {
	assertion, filename string
	line                int32
	function            string
}

func (e assertionError) Error() string {
	return fmt.Sprintf("%s:%d: %s: assertion %s failed", e.filename, e.line, e.function, e.assertion)
}

func VaList(address uintptr, args ...any) uintptr {
	for i, value := range args {
		slot := (*uint64)(ptr(address + uintptr(i)*8))
		switch v := value.(type) {
		case uintptr:
			*slot = uint64(v)
		case unsafe.Pointer:
			*slot = uint64(uintptr(v))
		case int:
			*slot = uint64(v)
		case int8:
			*slot = uint64(v)
		case int16:
			*slot = uint64(v)
		case int32:
			*slot = uint64(v)
		case int64:
			*slot = uint64(v)
		case uint8:
			*slot = uint64(v)
		case uint16:
			*slot = uint64(v)
		case uint32:
			*slot = uint64(v)
		case uint64:
			*slot = v
		case float64:
			*slot = math.Float64bits(v)
		case nil:
			*slot = 0
		default:
			panic(fmt.Sprintf("unhandled C argument %T", value))
		}
	}
	return address
}

func nextArg(arguments *uintptr) uint64 {
	if *arguments == 0 {
		return 0
	}
	value := *(*uint64)(ptr(*arguments))
	*arguments += 8
	return value
}

func X__builtin_snprintf(t *TLS, dst uintptr, max uint64, format, arguments uintptr) int32 {
	return Xvsnprintf(t, dst, max, format, arguments)
}

func Xvsnprintf(_ *TLS, dst uintptr, max uint64, format, arguments uintptr) int32 {
	text := formatC(GoString(format), arguments)
	if max != 0 {
		i := min(uint64(len(text)), max-1)
		copy(GoBytes(dst, int(i)+1), text[:i]+"\x00")
	}
	return int32(len(text))
}

func Xsprintf(_ *TLS, dst, format, arguments uintptr) int32 {
	text := formatC(GoString(format), arguments)
	copy(GoBytes(dst, len(text)+1), text+"\x00")
	return int32(len(text))
}

// formatC implements the C conversions used by the engine's string and
// diagnostic templates. C long is 64 bits in the translated WASI ABI.
func formatC(format string, arguments uintptr) string {
	var out strings.Builder
	for format != "" {
		position := strings.IndexByte(format, '%')
		if position < 0 {
			out.WriteString(format)
			break
		}
		out.WriteString(format[:position])
		format = format[position+1:]
		i := 0
		for i < len(format) && strings.ContainsRune("-+ #0", rune(format[i])) {
			i++
		}
		spec := format[:i]
		i, spec = formatField(format, i, spec, &arguments)
		if i < len(format) && format[i] == '.' {
			spec += "."
			i, spec = formatField(format, i+1, spec, &arguments)
		}
		length := i
		for i < len(format) && strings.ContainsRune("hlzjtL", rune(format[i])) {
			i++
		}
		if i == len(format) {
			break
		}
		wide := strings.ContainsAny(format[length:i], "lzjt")
		var value any
		verb := format[i]
		format = format[i+1:]
		switch verb {
		case '%':
			out.WriteByte('%')
			continue
		case 'c':
			value = string([]byte{byte(nextArg(&arguments))})
			verb = 's'
		case 's':
			p := uintptr(nextArg(&arguments))
			value = "(null)"
			if p != 0 {
				value = GoString(p)
			}
		case 'd', 'i':
			v := nextArg(&arguments)
			value = int64(v)
			if !wide {
				value = int32(v)
			}
			verb = 'd'
		case 'u', 'x', 'X', 'o':
			v := nextArg(&arguments)
			value = v
			if !wide {
				value = uint32(v)
			}
			if verb == 'u' {
				verb = 'd'
			}
		case 'e', 'E', 'f', 'F', 'g', 'G':
			value = math.Float64frombits(nextArg(&arguments))
		case 'p':
			value, verb, spec = nextArg(&arguments), 'x', "#"+spec
		default:
			panic("unsupported compiler format conversion " + string(verb))
		}
		_, _ = fmt.Fprintf(&out, "%"+spec+string(verb), value)
	}
	return out.String()
}

func formatField(text string, i int, spec string, args *uintptr) (int, string) {
	if i < len(text) && text[i] == '*' {
		return i + 1, spec + strconv.Itoa(int(int32(nextArg(args))))
	}
	start := i
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	return i, spec + text[start:i]
}

func Xsscanf(_ *TLS, input, pattern, arguments uintptr) int32 {
	// The codepage reader scans pairs of integers in decimal, octal or hex.
	switch GoString(pattern) {
	case "%i %i":
		s := GoString(input)
		count := int32(0)
		for range 2 {
			value, consumed := scanInteger(s, 0)
			if consumed == 0 {
				break
			}
			*(*int32)(ptr(uintptr(nextArg(&arguments)))) = int32(value)
			count++
			s = s[consumed:]
		}
		return count
	default:
		panic("unsupported compiler scan format " + GoString(pattern))
	}
}
