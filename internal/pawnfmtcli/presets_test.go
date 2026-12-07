package pawnfmtcli

import (
	"bytes"
	"strings"
	"testing"
)

func TestStylePresetFlags(t *testing.T) {
	const input = "public plugin_init(){\r\nreturn __LINE__\r\n}"
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"implicit default", nil, 0, "public plugin_init(){\r\n    return __LINE__\r\n}"},
		{"explicit default", []string{"--style=default"}, 0, "public plugin_init(){\r\n    return __LINE__\r\n}"},
		{"stock tabs", []string{"--style=stock-tabs"}, 0, "public plugin_init(){\r\n\treturn __LINE__\r\n}"},
		{"override before preset", []string{"--indent=spaces", "--width=2", "--braces=space", "--style=stock-tabs"}, 0, "public plugin_init() {\r\n  return __LINE__\r\n}"},
		{"override after preset", []string{"--style=stock-tabs", "--indent=spaces", "--width=2", "--braces=space"}, 0, "public plugin_init() {\r\n  return __LINE__\r\n}"},
		{"reject unknown preset", []string{"--style=unpublished"}, 2, ""},
		{"keep width validation for tabs", []string{"--style=stock-tabs", "--width=0"}, 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, log bytes.Buffer
			if status := Run("pawnfmt", tc.args, strings.NewReader(input), &out, &log); status != tc.code || out.String() != tc.want {
				t.Fatalf("exit %d, stdout=%q, stderr=%q; want %d, stdout=%q", status, &out, &log, tc.code, tc.want)
			}
			if tc.code != 2 && log.Len() != 0 || tc.code == 2 && log.Len() == 0 {
				t.Fatalf("unexpected stderr: %q", &log)
			}
		})
	}
}

func TestStrictStyleThroughCLI(t *testing.T) {
	var out, log bytes.Buffer
	input := "public main( ) {\nreturn 7\n}\n"
	want := "public main()\n{\n    return 7;\n}\n"
	if status := Run("pawnfmt", []string{"--style=strict"}, strings.NewReader(input), &out, &log); status != 0 || out.String() != want || log.Len() != 0 {
		t.Fatalf("exit %d, stdout=%q, stderr=%q; want %q", status, &out, &log, want)
	}
	out.Reset()
	if status := Run("pawnfmt", []string{"--style=strict"}, strings.NewReader("#include <unknown>\n"+input), &out, &log); status != 2 || out.Len() != 0 || !strings.Contains(log.String(), "withheld") {
		t.Fatalf("unproven include: exit %d, stdout=%q, stderr=%q", status, &out, &log)
	}
}
