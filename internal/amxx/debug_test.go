package amxx

import (
	"bytes"
	"encoding/hex"
	"math"
	"testing"
)

func TestDebugInfoMatchesReferenceTables(t *testing.T) {
	// Extracted from the pinned compiler's debug build of simple.sma.
	const wantHex = "81000000eff1080800000100020001000300010000000800000073696d706c652e736d61000c000000000000001000000001000000080000000000080000002000000009000000706c7567696e5f696e69740000005f000100626f6f6c000200616e79000000000000000000000000000000000000000000000000000000000000"
	want, err := hex.DecodeString(wantHex)
	if err != nil {
		t.Fatal(err)
	}
	debug := DebugInfo{
		FileVersion: 8,
		AMXVersion:  8,
		Lines:       []DebugLine{{12, 0}, {16, 1}},
		Symbols: []DebugSymbol{{
			Address: 8, CodeStart: 8, CodeEnd: 32, Kind: 9,
			Name: "plugin_init", LegacyPadding: len(" 00000008 00000020 9 0"),
		}},
		Tags:       []DebugTag{{0, "_"}, {1, "bool"}, {2, "any"}},
		Automatons: []DebugAutomaton{{}},
	}
	debug.AddFile(8, "default.inc")
	debug.AddFile(8, "simple.sma")
	got, err := debug.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("debug chunk = %x, want %x", got, want)
	}
}

func TestDebugInfoRejectsInvalidPadding(t *testing.T) {
	for _, symbols := range [][]DebugSymbol{
		{{LegacyPadding: -1}},
		{{LegacyPadding: math.MaxInt32}},
		{{LegacyPadding: math.MaxInt32}, {LegacyPadding: 1}},
	} {
		debug := DebugInfo{Symbols: symbols}
		if data, err := debug.MarshalBinary(); err == nil || data != nil {
			t.Errorf("symbols with invalid padding produced %d bytes and error %v", len(data), err)
		}
	}
}
