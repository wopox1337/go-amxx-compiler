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

func insert_dbgfile(tls *compilerContext, filename uintptr) {
	if tls.writesDebugInfo() {
		name := strings.TrimLeft(libc.GoString(filename), " \t")
		name, _ = tls.artifactName(name)
		tls.debug.AddFile(uint32(tls.state.code_idx), name)
	}
}

func insert_dbgline(tls *compilerContext, line int32) {
	if !tls.writesDebugInfo() {
		return
	}
	if line > 0 {
		line--
	}
	tls.debug.Lines = append(tls.debug.Lines, amxx.DebugLine{Address: uint32(tls.state.code_idx), Line: uint32(line)})
}

func (tls *compilerContext) writesDebugInfo() bool {
	return tls.state.sc_status == statWRITE && tls.state.sc_debug&sSYMBOLIC != 0
}

func resetDebugInfo(tls *compilerContext) {
	tls.debug = amxx.DebugInfo{}
}

func appendDebugInfo(tls *compilerContext, output uintptr) {
	debug := tls.debug
	resetDebugInfo(tls)
	debug.FileVersion = CUR_FILE_VERSION
	debug.AMXVersion = MIN_AMX_VERSION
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
}

// CString is process-lifetime storage for a diagnostic argument.
var debugTableName, _ = libc.CString("debug information")

func debugConstant(address uintptr) *constvalue {
	return (*constvalue)(__ccgo_ptr(address))
}

func debugConstantName(entry *constvalue) string {
	return libc.GoString(uintptr(unsafe.Pointer(&entry.Fname[0])))
}

func appendDebugSymbol(tls *compilerContext, buffer uintptr) {
	record := libc.GoString(buffer)
	payload := strings.TrimPrefix(record, "S:")
	addressText, rest, _ := strings.Cut(payload, " ")
	address, err := parseDebugHex(addressText)
	if err != nil {
		panic(fmt.Errorf("decode Pawn debug symbol %q: %w", record, err))
	}
	if err := collectDebugSymbol(&tls.debug, address, rest); err != nil {
		panic(err)
	}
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
