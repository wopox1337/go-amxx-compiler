package compat

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These are compatibility observations. Changes to incorrect legacy behavior
// must update the catalog and assert the corrected behavior separately.
func TestLegacyCompilerRegressions(t *testing.T) {
	compiler := buildCompiler(t)
	build := func(t *testing.T, source string) result {
		t.Helper()
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "legacy.sma"), source)
		return runCompiler(t, compiler, dir, []string{"legacy.sma", "-oresult", "-d0"})
	}
	success := func(t *testing.T, r result) []byte {
		t.Helper()
		if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
			t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
		}
		_, image := decodePlugin(t, r.files["result.amxx"])
		return image
	}
	t.Run("927_enum_extent_and_ellipsis", func(t *testing.T) {
		r := build(t, `enum _:Rows { RowFirst, RowSecond, RowThird, RowEnd }
new byShape[Rows] = { -7, ... };
new byValue[RowEnd] = { -7, ... };
new byLiteral[3] = { -7, ... };
public probe(slot, which) {
    switch (which) {
        case 0: return byShape[slot];
        case 1: return byValue[slot];
    }
    return byLiteral[slot];
}
`)
		if strings.Contains(r.stdout, "warning ") {
			t.Fatalf("unexpected diagnostic: %s", r.stdout)
		}
		data := regressionData(t, success(t, r))
		want := []int32{-7, 0, 0, 0, -7, -7, -7, -7, -7, -7}
		if len(data) < len(want)*4 {
			t.Fatalf("AMX DATA too small: %d bytes", len(data))
		}
		got := make([]int32, len(want))
		for i := range got {
			got[i] = int32(binary.LittleEndian.Uint32(data[4*i:]))
		}
		if !slices.Equal(got, want) {
			t.Fatalf("AMX DATA cells = %v; want %v", got, want)
		}
	})
	t.Run("1074_typed_array_index", func(t *testing.T) {
		// Isolate tag propagation from the SDK and VM. The two overloads
		// distinguish a mixed-tag addition from Float+Float.
		const declarations = `#pragma rational Float
native Float:to_float(value);
native Float:add_floats(Float:left, Float:right);
native Float:operator+(Float:left, Float:right) = add_floats;
stock Float:operator+(Float:left, right) {
    return add_floats(left, to_float(right));
}
enum Axis { AxisFirst, AxisSecond, AxisThird }
`
		for _, tc := range []struct {
			index    string
			warnings int
			natives  []string
		}{
			{"AxisFirst", 2, []string{"to_float", "add_floats"}},
			{"_:AxisFirst", 0, []string{"to_float", "add_floats"}},
			{"0", 0, []string{"add_floats"}},
		} {
			r := build(t, declarations+`public probe() {
    new Float:coordinates[3];
    coordinates[`+tc.index+`] = 5.0;
    coordinates[`+tc.index+`] += 5.0;
    return _:coordinates[0];
}
`)
			if got := strings.Count(r.stdout, "warning 213:"); got != tc.warnings {
				t.Fatalf("%s: warning 213 count = %d, want %d\n%s", tc.index, got, tc.warnings, r.stdout)
			}
			if got := regressionNatives(t, success(t, r)); !slices.Equal(got, tc.natives) {
				t.Fatalf("%s: linked natives = %v; want %v", tc.index, got, tc.natives)
			}
		}
	})
	t.Run("820_dialect_quote_escape", func(t *testing.T) {
		const body = `public probe(slot) { return greeting[slot]; }
`
		for _, src := range []string{
			`new greeting[] = "say ^"hello^"";
`,
			`#pragma ctrlchar '\'
new greeting[] = "say \"hello\"";
`,
		} {
			data := regressionData(t, success(t, build(t, src+body)))
			want := make([]byte, (len(`say "hello"`)+1)*4)
			for i, character := range []byte(`say "hello"`) {
				want[i*4] = character
			}
			if !bytes.HasPrefix(data, want) {
				t.Errorf("quoted Pawn string DATA differs for %q", src)
			}
		}
		bad := build(t, `new greeting[] = "say \"hello\"";
`+body)
		// The wrapper exit status can differ between compiler versions.
		if len(bad.files["result.amxx"]) != 0 || !strings.Contains(bad.stdout, "error 001:") {
			t.Fatalf("unconfigured backslash escape was not rejected: %s", bad.stdout)
		}
	})
}

func regressionData(t *testing.T, image []byte) []byte {
	t.Helper()
	if len(image) < 56 {
		t.Fatal("truncated AMX header")
	}
	offset := binary.LittleEndian.Uint32(image[16:])
	if uint64(offset) > uint64(len(image)) {
		t.Fatal("invalid AMX DATA offset")
	}
	return image[offset:]
}

func regressionNatives(t *testing.T, image []byte) []string {
	t.Helper()
	if len(image) < 56 {
		t.Fatal("truncated AMX header")
	}
	start := int(binary.LittleEndian.Uint32(image[36:]))
	end := int(binary.LittleEndian.Uint32(image[40:]))
	width := int(binary.LittleEndian.Uint16(image[10:]))
	if start < 56 || end < start || end > len(image) || width != 8 || (end-start)%width != 0 {
		t.Fatal("invalid AMX native table")
	}
	var names []string
	for offset := start; offset < end; offset += width {
		nameOffset := int(binary.LittleEndian.Uint32(image[offset+4:]))
		if nameOffset < end || nameOffset >= len(image) {
			t.Fatal("invalid AMX native name offset")
		}
		name, _, ok := bytes.Cut(image[nameOffset:], []byte{0})
		if !ok {
			t.Fatal("unterminated AMX native name")
		}
		names = append(names, string(name))
	}
	return names
}
