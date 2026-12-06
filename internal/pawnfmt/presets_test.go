package pawnfmt

import (
	"bytes"
	"testing"
)

func TestPresetsPreserveDefaultAndPhysicalLines(t *testing.T) {
	src := []byte("public thing(){\r\nif (ready)\r\n  return __LINE__\r\nreturn 7\r\n}")
	baseline, err := Format("test.sma", src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want string
	}{
		{"default", "public thing(){\r\n    if (ready)\r\n        return __LINE__\r\n    return 7\r\n}"},
		{"stock-tabs", "public thing(){\r\n\tif (ready)\r\n\t\treturn __LINE__\r\n\treturn 7\r\n}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := Preset(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			result, err := Format("test.sma", src, opts)
			if err != nil || result.Withheld || string(result.Source) != tc.want {
				t.Fatalf("format %s: %q, %v; want %q", tc.name, result.Source, err, tc.want)
			}
			if tc.name == "default" && (!bytes.Equal(baseline.Source, result.Source) || baseline.Withheld != result.Withheld) {
				t.Fatal("explicit default differs from the original zero-value options")
			}
			again, err := Format("test.sma", result.Source, opts)
			if err != nil || again.Withheld || len(again.Edits) != 0 || !bytes.Equal(again.Source, result.Source) {
				t.Fatalf("preset is not idempotent: %+v, %v", again, err)
			}
		})
	}
	if _, err := Preset("hlds-run"); err == nil {
		t.Fatal("unrecognized/ unpublished style should fail, not fall back")
	}
}
