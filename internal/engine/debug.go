package engine

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"github.com/wopox1337/go-amxx-compiler/internal/amxx"
	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func appendDebugInfo(tls *compilerContext, output uintptr) {
	debug := amxx.DebugInfo{FileVersion: CUR_FILE_VERSION, AMXVersion: MIN_AMX_VERSION}
	for i := int32(0); ; i++ {
		record := get_dbgstring(tls, i)
		if record == 0 {
			break
		}
		if err := collectDebugRecord(&debug, libc.GoString(record)); err != nil {
			panic(err)
		}
	}
	for entry := debugConstant(tls.state.tagname_tab.Fnext); entry != nil; entry = debugConstant(entry.Fnext) {
		debug.Tags = append(debug.Tags, amxx.DebugTag{ID: uint16(entry.Fvalue), Name: debugConstantName(entry)})
	}
	for entry := debugConstant(tls.state.sc_automaton_tab.Fnext); entry != nil; entry = debugConstant(entry.Fnext) {
		debug.Automatons = append(debug.Automatons, amxx.DebugAutomaton{
			ID: uint16(entry.Findex), Address: uint32(entry.Fvalue), Name: debugConstantName(entry),
		})
	}
	for entry := debugConstant(tls.state.sc_state_tab.Fnext); entry != nil; entry = debugConstant(entry.Fnext) {
		debug.States = append(debug.States, amxx.DebugState{
			ID: uint16(entry.Fvalue), Automaton: uint16(entry.Findex), Name: debugConstantName(entry),
		})
	}

	data, err := debug.MarshalBinary()
	if err != nil {
		arguments := tls.Alloc(16)
		defer tls.Free(16)
		error1(tls, 102, libc.VaList(arguments, debugTableName))
		return
	}
	if pc_writebin(tls, output, uintptr(unsafe.Pointer(&data[0])), int32(len(data))) == 0 {
		tls.state.writeerror = 1
	}
	runtime.KeepAlive(data)
	delete_dbgstringtable(tls)
}

// CString is process-lifetime storage for a diagnostic argument.
var debugTableName, _ = libc.CString("debug information")

func debugConstant(address uintptr) *constvalue {
	return (*constvalue)(__ccgo_ptr(address))
}

func debugConstantName(entry *constvalue) string {
	return libc.GoString(uintptr(unsafe.Pointer(&entry.Fname[0])))
}

func collectDebugRecord(debug *amxx.DebugInfo, record string) error {
	kind, payload, _ := strings.Cut(record, ":")
	addressText, rest, _ := strings.Cut(payload, " ")
	address, err := parseDebugHex(addressText)
	if err != nil {
		return fmt.Errorf("decode Pawn debug record %q: %w", record, err)
	}

	switch kind {
	case "F":
		debug.AddFile(address, strings.TrimLeft(rest, " \t"))
	case "L":
		line, err := parseDebugHex(rest)
		if err != nil {
			return err
		}
		debug.Lines = append(debug.Lines, amxx.DebugLine{Address: address, Line: line})
	case "S":
		return collectDebugSymbol(debug, address, rest)
	default:
		return fmt.Errorf("invalid Pawn debug record %q", record)
	}
	return nil
}

func collectDebugSymbol(debug *amxx.DebugInfo, address uint32, rest string) error {
	tagText, data, _ := strings.Cut(rest, ":")
	name, tail, found := strings.Cut(strings.TrimLeft(data, " \t"), " ")
	fields := strings.Fields(tail)
	if !found || len(fields) < 4 {
		return fmt.Errorf("invalid Pawn debug symbol %q", rest)
	}
	tag, err := parseDebugHex(tagText)
	if err != nil {
		return err
	}
	var values [4]uint32
	for i, field := range fields[:4] {
		values[i], err = parseDebugHex(field)
		if err != nil {
			return err
		}
	}
	symbol := amxx.DebugSymbol{
		Address: address, Tag: uint16(tag), Name: name,
		CodeStart: values[0], CodeEnd: values[1], Kind: byte(values[2]), Class: byte(values[3]),
		LegacyPadding: len(tail) + 1,
	}
	if dims := fields[4:]; len(dims) != 0 {
		if len(dims) < 2 || dims[0] != "[" || dims[len(dims)-1] != "]" {
			return fmt.Errorf("invalid Pawn debug dimensions %q", rest)
		}
		for _, dim := range dims[1 : len(dims)-1] {
			tagText, sizeText, _ := strings.Cut(dim, ":")
			tag, err := parseDebugHex(tagText)
			if err != nil {
				return err
			}
			size, err := parseDebugHex(sizeText)
			if err != nil {
				return err
			}
			symbol.Dimensions = append(symbol.Dimensions, amxx.DebugDimension{Tag: uint16(tag), Size: size})
		}
	}
	debug.Symbols = append(debug.Symbols, symbol)
	return nil
}

func parseDebugHex(text string) (uint32, error) {
	value, err := strconv.ParseUint(strings.TrimSpace(text), 16, 32)
	return uint32(value), err
}
