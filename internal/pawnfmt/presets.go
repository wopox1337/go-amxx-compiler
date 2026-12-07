package pawnfmt

import "fmt"

// Preset returns a formatting profile. Presets do not change the Pawn
// parser/dialect options; callers can set Options.Parse separately.
func Preset(name string) (Options, error) {
	switch name {
	case "default":
		return Options{Indent: Spaces, Width: 4, Braces: PreserveBraces, TightSemicolons: true}, nil
	case "stock-tabs":
		// Matches indentation in stock AMX Mod X plugins without turning
		// other conventions seen in those sources into formatting rules.
		return Options{Indent: Tabs, Width: 4, Braces: PreserveBraces}, nil
	case "strict":
		return Options{Indent: Spaces, Width: 4, Braces: PreserveBraces, Strict: true}, nil
	default:
		return Options{}, fmt.Errorf("unknown style %q (choose default, stock-tabs or strict)", name)
	}
}
