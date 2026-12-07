package pawnlint

import "testing"

func TestEnumInitializerEllipsis(t *testing.T) {
	const simple = "enum _:Rows { First, Second, End };\n"
	const ambiguous = "new byShape[Rows] = { -7, ... };\n"
	enabled := configured(t, `{"rules":{"amxx.enum-initializer-ellipsis":"warning"}}`)
	tests := []struct {
		name, source string
		want         bool
	}{
		{"enum root", simple + ambiguous, true},
		{"named implicit tag", "enum Rows { First, Second, End };\n" + ambiguous, true},
		{"numeric count", simple + "new ordinary[3] = { -7, ... };\n", false},
		{"enum member count", simple + "new ordinary[End] = { -7, ... };\n", false},
		{"scalar constant count", "const Rows=3;\n" + ambiguous, false},
		{"computed layout", simple + "new shape[Rows + 0] = { -7, ... };\n", false},
		{"explicit fields", simple + "new byShape[Rows] = { -7, -7, -7 };\n", false},
		{"zero fill", simple + "new byShape[Rows] = { 0, ... };\n", false},
		{"field array", "enum _:Rows { First[3], Second };\nnew shape[Rows] = { {1, ...}, 2 };\n", false},
		{"non-default enum offsets", "enum _:Rows { First=0, Second=1, End=2 };\n" + ambiguous, false},
		{"local scope", simple + "public main() { new v[Rows] = { -7, ... }; return v[0]; }\n", false},
		{"forward enum", ambiguous + simple, false},
		{"conditional enum", "#if 1\n" + simple + "#endif\n" + ambiguous, false},
		{"unverified macro", "#define Rows 3\n" + simple + ambiguous, false},
		{"unknown include", "#include <custom>\n" + simple + ambiguous, false},
		{"invalid declaration", simple + "new shape[Rows] = { -7, ...;\n", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file := File{Path: "fixture.sma", Source: []byte(tc.source)}
			got, err := enabled.Analyze(file)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want {
				if len(got) != 1 || got[0].Rule != EnumInitializerEllipsis || tc.source[got[0].Start.Offset:got[0].End.Offset] != "..." {
					t.Fatalf("want warning on ellipsis: %+v", got)
				}
			} else if len(got) != 0 {
				t.Fatalf("unexpected findings: %+v", got)
			}
			defaults, err := configured(t, "{}").Analyze(file)
			if err != nil || len(defaults) != 0 {
				t.Fatalf("default behavior changed: %+v, %v", defaults, err)
			}
		})
	}
}
