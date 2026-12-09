package compiler_test

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

// AMXX_UPSTREAM in compatibility CI points to the pinned AMX Mod X 1.10
// checkout. Assert the fixture identities so unrelated editions cannot
// silently become the measurement corpus.
func TestCompileExperimentalStockCorpus(t *testing.T) {
	upstream := os.Getenv("AMXX_UPSTREAM")
	if upstream == "" {
		t.Skip("requires pinned AMX Mod X checkout in AMXX_UPSTREAM")
	}
	stock := os.DirFS(filepath.Join(upstream, "plugins"))
	sdk, err := fs.Sub(stock, "include")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []struct {
		name, digest string
	}{
		{"admincmd.sma", "d30b6a3f3b8a7bc7dd689f6709eb7668f5144bacf8bcc2f3360e9659be620713"},
		{"adminvote.sma", "d2a0cd295db73902023642bac12976213410470f2c82a84621b6508c7e743e5e"},
		{"mapchooser.sma", "cb1957566a6412ca224f00d12df1304d4ac3074272b91c883465444f1173f907"},
		{"timeleft.sma", "4c62870de271e1a42e8f9755a1eb8a3544fcf7d6d24e5ea62a68f1636d47337c"},
		{"tfc/stats.sma", "991f4cccf8a0feae9c61d004a0309dc98138cfdebdc2719b812d8c06e27adaf9"},
	} {
		t.Run(source.name, func(t *testing.T) {
			data, err := fs.ReadFile(stock, source.name)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != source.digest {
				t.Fatalf("fixture hash %s; expected %s at the pinned upstream commit", got, source.digest)
			}
			for _, mode := range []struct {
				name    string
				debug   compiler.DebugLevel
				compact bool
			}{
				{"plain", compiler.DebugNone, false},
				{"debug", compiler.DebugSymbols, false},
				{"compact", compiler.DebugNone, true},
			} {
				t.Run(mode.name, func(t *testing.T) {
					req := compiler.Request{
						SourcePath: source.name, SDK: sdk, Debug: mode.debug, Compact: mode.compact,
						FS: fstest.MapFS{source.name: {Data: data}},
					}
					before, err := compiler.Compile(t.Context(), req)
					if err != nil || before.Artifact == nil {
						t.Fatalf("ordinary compile: %v %+v", err, before)
					}
					count := stockNativeCount(t, before.Artifact.Bytes)
					after, report, err := compiler.CompileExperimental(t.Context(), req, compiler.PruneReturnJumps)
					want := compiler.OptimizationReport{Status: compiler.OptimizationUnchanged}
					if err != nil || report != want || !reflect.DeepEqual(before, after) {
						t.Fatalf("expected byte-identical AMXX and ordinary metadata; report=%+v err=%v", report, err)
					}
					t.Logf("%d native imports, %d AMXX bytes unchanged", count, len(after.Artifact.Bytes))
				})
			}
		})
	}
}

func stockNativeCount(t *testing.T, data []byte) int {
	t.Helper()
	le := binary.LittleEndian
	if len(data) < 24 || string(data[:4]) != "XXMA" || data[6] != 1 || data[7] != 4 {
		t.Fatal("expected a single 32-bit AMXX image")
	}
	offset := le.Uint32(data[20:24])
	if offset < 24 || uint64(offset) >= uint64(len(data)) {
		t.Fatal("AMXX image offset outside the container")
	}
	r, err := zlib.NewReader(bytes.NewReader(data[offset:]))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var header [44]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		t.Fatal(err)
	}
	// Within the original AMX header, the libraries table immediately
	// follows the natives table, in both the compact and plain formats.
	natives, libraries := le.Uint32(header[36:40]), le.Uint32(header[40:44])
	size := uint32(le.Uint16(header[10:12]))
	if natives < uint32(len(header)) || libraries <= natives || libraries > le.Uint32(header[12:16]) ||
		size != 8 || (libraries-natives)%size != 0 {
		t.Fatalf("expected a nonempty native table: begin=%d end=%d definition size=%d", natives, libraries, size)
	}
	return int((libraries - natives) / size)
}
