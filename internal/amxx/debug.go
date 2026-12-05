package amxx

import (
	"encoding/binary"
	"errors"
	"math"
)

// DebugInfo is the symbol information appended to a 32-bit AMX image.
type DebugInfo struct {
	FileVersion, AMXVersion byte
	files                   []debugFile
	Lines                   []DebugLine
	Symbols                 []DebugSymbol
	Tags                    []DebugTag
	Automatons              []DebugAutomaton
	States                  []DebugState
}

type debugFile struct {
	address uint32
	name    string
}

type DebugLine struct {
	Address uint32
	Line    uint32
}

type DebugSymbol struct {
	Address, CodeStart, CodeEnd uint32
	Tag                         uint16
	Kind, Class                 byte
	Name                        string
	Dimensions                  []DebugDimension

	// LegacyPadding is the length of the textual fields after the symbol name.
	// Pawn counted these fields in the chunk size even though it wrote them as
	// fixed-width binary fields. The AMXX wrapper used that declared size.
	LegacyPadding int
}

type DebugDimension struct {
	Tag  uint16
	Size uint32
}

type DebugTag struct {
	ID   uint16
	Name string
}

type DebugAutomaton struct {
	ID      uint16
	Address uint32
	Name    string
}

type DebugState struct {
	ID, Automaton uint16
	Name          string
}

// AddFile records the source active at an instruction address. The last source
// at a given address takes precedence when consecutive includes emit no code.
func (d *DebugInfo) AddFile(address uint32, name string) {
	entry := debugFile{address: address, name: name}
	if n := len(d.files); n != 0 && d.files[n-1].address == address {
		d.files[n-1] = entry
		return
	}
	d.files = append(d.files, entry)
}

// MarshalBinary encodes the debug header and tables in Pawn file order.
func (d *DebugInfo) MarshalBinary() ([]byte, error) {
	out := make([]byte, debugHeaderSize)
	endian := binary.LittleEndian
	endian.PutUint16(out[4:6], debugMagic)
	out[6], out[7] = d.FileVersion, d.AMXVersion

	counts := [...]int{len(d.files), len(d.Lines), len(d.Symbols), len(d.Tags), len(d.Automatons), len(d.States)}
	for i, count := range counts {
		endian.PutUint16(out[10+2*i:], uint16(count))
	}

	put16 := func(n uint16) { out = endian.AppendUint16(out, n) }
	put32 := func(n uint32) { out = endian.AppendUint32(out, n) }
	putString := func(s string) {
		out = append(out, s...)
		out = append(out, 0)
	}

	for _, file := range d.files {
		put32(file.address)
		putString(file.name)
	}
	for _, line := range d.Lines {
		put32(line.Address)
		put32(line.Line)
	}
	var padding uint64
	for _, symbol := range d.Symbols {
		if symbol.LegacyPadding < 0 {
			return nil, errors.New("invalid AMX debug padding")
		}
		padding += uint64(symbol.LegacyPadding)
		if padding > math.MaxInt32 {
			return nil, errors.New("AMX debug section is too large")
		}
		put32(symbol.Address)
		put16(symbol.Tag)
		put32(symbol.CodeStart)
		put32(symbol.CodeEnd)
		out = append(out, symbol.Kind, symbol.Class)
		put16(uint16(len(symbol.Dimensions)))
		putString(symbol.Name)
		for _, dim := range symbol.Dimensions {
			put16(dim.Tag)
			put32(dim.Size)
		}
	}
	for _, tag := range d.Tags {
		put16(tag.ID)
		putString(tag.Name)
	}
	for _, automaton := range d.Automatons {
		put16(automaton.ID)
		put32(automaton.Address)
		putString(automaton.Name)
	}
	for _, state := range d.States {
		put16(state.ID)
		put16(state.Automaton)
		putString(state.Name)
	}
	if uint64(len(out))+padding > math.MaxInt32 {
		return nil, errors.New("AMX debug section is too large")
	}
	out = append(out, make([]byte, int(padding))...)
	endian.PutUint32(out, uint32(len(out)))
	return out, nil
}
