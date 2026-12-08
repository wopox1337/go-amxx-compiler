package engine

import (
	"bytes"
	"context"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRawEmissionObservation(t *testing.T) {
	const plain = "public result() {\n    return 7;\n}\n"
	const raw = "public result() {\n#emit const.pri 7\n    return 7;\n}\n"
	const nested = "public result() {\n#if defined USE_RAW\n    #include \"raw.inc\"\n#endif\n    return 7;\n}\n"
	for _, tc := range []struct {
		name, source, argument string
		want                   rawEmissionStatus
	}{
		{"ordinary", plain, "", rawEmissionAbsent},
		{"direct", raw, "", rawEmissionPresent},
		{"direct conditional", "public result() {\n#if 0\n#emit const.pri 7\n#endif\n    return 7;\n}\n", "", rawEmissionPresent},
		{"active include", nested, "USE_RAW=1", rawEmissionPresent},
		{"inactive include", nested, "", rawEmissionAbsent},
		{"comment", "// #emit const.pri 7\n" + plain, "", rawEmissionAbsent},
		{"unused procedure", "stock unused() {\n#emit const.pri 7\n    return 7;\n}\n" + plain, "", rawEmissionAbsent},
		{"listing", raw, "-l", rawEmissionUnobserved},
		{"failed", raw + "#include \"does_not_exist.inc\"\n", "", rawEmissionUnobserved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			open := func(_ context.Context, name string) (io.ReadCloser, int64, error) {
				name = path.Clean(strings.ReplaceAll(name, "\\", "/"))
				var source string
				switch name {
				case "plugin.sma":
					source = tc.source
				case "raw.inc":
					source = "#emit const.pri 7\n"
				default:
					return nil, 0, os.ErrNotExist
				}
				return io.NopCloser(strings.NewReader(source)), int64(len(source)), nil
			}
			args := []string{"amxxpc", "plugin.sma", "-d0", "-oplugin"}
			if tc.argument != "" {
				args = append(args, tc.argument)
			}
			permits := int64(compilePermits)
			if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
				permits = 1 // Match the audited parallel virtual-source path.
			}
			var normalLog, observedLog bytes.Buffer
			off, offErr := CompileWithSources(t.Context(), args, &normalLog, nil, DefaultLimits(), Reproducibility{}, open, true)
			on, onErr := compileScheduled(t.Context(), args, &observedLog, nil, DefaultLimits(), Reproducibility{}, open, true, permits, observeCompileLayout)
			if offErr != nil || onErr != nil || (on.Code > 1) != (tc.name == "failed") {
				t.Fatalf("unexpected result: normal=%+v (%v), observed=%+v (%v), log=%q", off, offErr, on, onErr, observedLog.String())
			}
			if off.rawEmission != rawEmissionUnobserved || on.rawEmission != tc.want {
				t.Fatalf("normal=%d, observed=%d, want observed=%d", off.rawEmission, on.rawEmission, tc.want)
			}
			if off.Code != on.Code || off.Kind != on.Kind || off.Path != on.Path ||
				!bytes.Equal(off.Data, on.Data) || !bytes.Equal(normalLog.Bytes(), observedLog.Bytes()) {
				t.Fatal("observation changed the compile result or diagnostics")
			}
		})
	}
}

func TestRawEmissionObservationFromDisk(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "test.sma")
	for name, content := range map[string]string{
		source:                        "public result() {\n#include \"raw.inc\"\n    return 7;\n}\n",
		filepath.Join(dir, "raw.inc"): "#emit const.pri 7\n",
	} {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"amxxpc", source, "-a", "-d0", "-o" + filepath.Join(dir, "test")}
	out, err := compileScheduled(t.Context(), args, nil, nil, DefaultLimits(), Reproducibility{}, nil, true, compilePermits, observeCompileLayout)
	if err != nil || out.Code != 0 || out.Kind != Assembly || out.rawEmission != rawEmissionPresent {
		t.Fatalf("disk compile returned %+v (%v)", out, err)
	}
}
