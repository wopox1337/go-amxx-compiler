package compat

import (
	"bytes"
	"encoding/binary"
	"os"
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

// An enum constant used as an offset into a homogeneous array must
// not change the stored element's tag or select a different overload.
func TestCompilerEnumIndexTags(t *testing.T) {
	compiler := buildCompiler(t)
	reference := os.Getenv("AMXX_REFERENCE")
	if reference != "" {
		reference = absolute(t, reference)
	}
	const declarations = `#pragma rational Float
native Float:to_float(value);
native Float:add_floats(Float:left, Float:right);
native Float:operator+(Float:left, Float:right) = add_floats;
stock Float:operator+(Float:left, right) {
    return add_floats(left, to_float(right));
}
enum Axis { AxisFirst, AxisSecond, AxisThird }
enum { AnonymousFirst, AnonymousSecond, AnonymousThird }
enum Record { Float:Distance[2], Count }
enum _:PlainRecord { Float:PlainDistance, PlainCount }
`
	floatNatives := []string{"add_floats"}
	mixedNatives := []string{"to_float", "add_floats"}
	build := func(t *testing.T, executable, source string, warnings int, natives []string) []byte {
		t.Helper()
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "index.sma"), declarations+source)
		r := runCompiler(t, executable, dir, []string{"index.sma", "-oresult", "-d0"})
		if r.exit != 0 || len(r.files["result.amxx"]) == 0 {
			t.Fatalf("compile exit %d: %s", r.exit, r.stdout)
		}
		if got := strings.Count(r.stdout, "warning "); got != warnings ||
			strings.Count(r.stdout, "warning 213:") != warnings {
			t.Fatalf("want %d warning 213 diagnostic(s), got:\n%s", warnings, r.stdout)
		}
		_, image := decodePlugin(t, r.files["result.amxx"])
		if got := regressionNatives(t, image); !slices.Equal(got, natives) {
			t.Fatalf("linked natives = %v; want %v", got, natives)
		}
		return image
	}
	homogeneous := func(index string) string {
		return `public probe() {
    new Float:coordinates[3];
    coordinates[` + index + `] = 5.0;
    coordinates[` + index + `] += 5.0;
    return _:coordinates[0];
}
`
	}
	numeric := build(t, compiler, homogeneous("0"), 0, floatNatives)
	for _, tc := range []struct {
		index    string
		warnings int
	}{
		{"AxisFirst", 2},
		{"_:AxisFirst", 0},
		{"AnonymousFirst", 0},
	} {
		t.Run(tc.index, func(t *testing.T) {
			source := homogeneous(tc.index)
			got := build(t, compiler, source, tc.warnings, floatNatives)
			if !bytes.Equal(got, numeric) {
				t.Fatal("enum offset should emit the same AMX image as a numeric offset")
			}
			if reference != "" {
				legacy := build(t, reference, source, tc.warnings, mixedNatives)
				if bytes.Equal(legacy, got) {
					t.Fatal("expected historical compiler to select the mixed overload")
				}
			}
		})
	}

	for _, tc := range []struct {
		name, body string
		natives    []string
	}{
		{"tagged_field", `new data[Record];
    data[Distance][1] = 3.0;
    data[Distance][1] += 5.0;
    return _:data[Distance][1];`, floatNatives},
		{"untyped_field", `new data[Axis];
    data[AxisFirst] = 3;
    return _:(5.0 + data[AxisFirst]);`, mixedNatives},
		{"untagged_shape", `new data[PlainRecord];
    data[PlainDistance] = 3.0;
    data[PlainDistance] += 5.0;
    return _:data[PlainDistance];`, floatNatives},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "public probe() {\n    " + tc.body + "\n}\n"
			got := build(t, compiler, source, 0, tc.natives)
			if reference != "" {
				legacy := build(t, reference, source, 0, tc.natives)
				if !bytes.Equal(legacy, got) {
					t.Fatal("genuine enum-shaped array differs from the reference compiler")
				}
			}
		})
	}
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
