package engine

import "testing"

func TestResolveWindowsPath(t *testing.T) {
	otherDrives := map[string]string{"D:": `D:\previous\dir`}
	for _, tc := range []struct {
		base string
		name string
		want string
		ok   bool
	}{
		{`C:\repo\src`, `helper.inc`, `C:\repo\src\helper.inc`, true},
		{`C:\repo\src`, `../include\helper.inc`, `C:\repo\include\helper.inc`, true},
		{`C:\repo\src`, `/include/helper.inc`, `C:\include\helper.inc`, true},
		{`C:\repo\src`, `c:include\helper.inc`, `C:\repo\src\include\helper.inc`, true},
		{`C:\repo\src`, `d:include/helper.inc`, `D:\previous\dir\include\helper.inc`, true},
		{`C:\repo\src`, `E:helper.inc`, "", false},
		{`C:\repo\src`, `D:\include\helper.inc`, `D:\include\helper.inc`, true},
		{`C:\repo\src`, `\\server\share\helper.inc`, `\\server\share\helper.inc`, true},
		{`\\server\share\repo\src`, `\helper.inc`, `\\server\share\helper.inc`, true},
	} {
		got, ok := resolveWindowsPath(tc.base, tc.name, otherDrives)
		if got != tc.want || ok != tc.ok {
			t.Errorf("base %q, name %q: got %q (%t), want %q (%t)", tc.base, tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
