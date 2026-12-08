package engine

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"testing"
)

// TestStockZeroPushLayout pins the real candidate in the stock DoD plugin,
// including the first PRI overwrite and later call that still reads len.
// It exercises a single fixed rewrite in a test-only image copy.
func TestStockZeroPushLayout(t *testing.T) {
	upstream := os.Getenv("AMXX_UPSTREAM")
	if upstream == "" {
		t.Skip("requires pinned AMX Mod X 1.10 checkout")
	}
	stock := os.DirFS(filepath.Join(upstream, "plugins"))
	const source = "dod/stats.sma"
	open := func(_ context.Context, name string) (io.ReadCloser, int64, error) {
		f, err := stock.Open(path.Clean(filepath.ToSlash(name)))
		if err != nil {
			return nil, 0, err
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, 0, err
		}
		return f, info.Size(), nil
	}
	out := observeStagedOptimizer(t, stock, source, "-d0", "-C-")
	if out.rawEmission != rawEmissionAbsent {
		t.Fatal("expected compiler-generated staged output without raw emission")
	}
	const alloc = "\t;$lcl g_Buffer2 fffff000\n\tstack fffff000\n\tzero.pri\n\taddr.alt fffff000\n\tfill 1000\n\t;$lcl len ffffeffc\n\tpush.c 0\n"
	const staged = "\tzero.s ffffeffc\n\t;$exp\n\tload.s.pri ffffeffc\n\tpush.pri\n\tpush.c 65b4\n\t;$par\n\taddr.alt ffffef7c\n\tload.s.pri ffffed90\n\tidxaddr\n"
	allocAt := bytes.Index(out.Data, []byte(alloc))
	pairAt := bytes.Index(out.Data, []byte(staged))
	procAt := bytes.LastIndex(out.Data[:max(0, allocAt)], []byte("\tproc\t;"))
	if bytes.Count(out.Data, []byte(staged)) != 1 || allocAt < 0 || pairAt <= allocAt ||
		procAt < 0 || !bytes.HasPrefix(out.Data[procAt:], []byte("\tproc\t; round_end\n")) ||
		bytes.Contains(out.Data[allocAt:pairAt], []byte("\tproc\t")) {
		t.Fatal("expected the local allocation and an unlabelled PRI overwrite in round_end")
	}

	cells := func(values ...uint32) []byte {
		data := make([]byte, 0, len(values)*4)
		for _, v := range values {
			data = binary.LittleEndian.AppendUint32(data, v)
		}
		return data
	}
	const buffer, length, players, playerIndex, count = 0xfffff000, 0xffffeffc, 0xffffef7c, 0xffffed90, 0xffffef78
	// Pinned assembler encodings; these are code-relative, not file offsets.
	body := cells(92, length, 3, length, 36, 39, 0x65b4, 14, players, 3, playerIndex, 27,
		36, 133, 0xffffef30, 133, 0xffffee94, 39, 0x6588, 14, players, 3, playerIndex, 27,
		36, 39, 0x6550, 3, length, 12, 0x3ff, 80, 36, 14, buffer, 3, length, 27, 36,
		39, 0x24, 123, 0x11, 44, 0x28, 43, 78, 17, length)
	allocCells := cells(44, buffer, 89, 14, buffer, 119, 0x1000, 39, 0)
	exit := cells(44, 4, 89, 44, 0x126c, 48)
	read := binary.LittleEndian.Uint32
	var unpadded []byte
	for _, align := range []int{4, 16} {
		t.Run(strconv.Itoa(align), func(t *testing.T) {
			var log bytes.Buffer
			args := []string{"amxxpc", source, "-d0", "-C-", "-A" + strconv.Itoa(align), "-oresult", "-iinclude"}
			o, err := compileScheduled(t.Context(), args, &log, nil, DefaultLimits(), Reproducibility{}, open, true, compilePermits, observeCompileLayout)
			if err != nil || o.Code > 1 || o.Kind != Image || len(o.Data) < 56 || o.rawEmission != rawEmissionAbsent || o.dataAlignment != align {
				t.Fatalf("no ordinary observed AMX image: code=%d err=%v\n%s", o.Code, err, &log)
			}
			image := o.Data
			before := bytes.Clone(image)
			if result, applied := pruneReturnJumps(image, o.rawEmission, o.dataAlignment); applied ||
				!bytes.Equal(before, image) || !bytes.Equal(before, result) {
				t.Fatal("the native-bearing stock image must remain unchanged under the existing opt-in")
			}
			cod, dat := int(read(image[12:])), int(read(image[16:]))
			publics, natives, libraries, names := int(read(image[32:])), int(read(image[36:])), int(read(image[40:])), int(read(image[52:]))
			if binary.LittleEndian.Uint16(image[8:]) != 0x10 || binary.LittleEndian.Uint16(image[10:]) != 8 ||
				publics < 56 || natives < publics || libraries < natives || names < libraries ||
				cod < names+2 || dat <= cod || dat > len(image) || (dat-cod)%align != 0 ||
				(natives-publics)%8 != 0 || (libraries-natives)%8 != 0 {
				t.Fatal("unexpected stock plain image layout")
			}
			name := func(entry int) string {
				offset := int(read(image[entry+4:]))
				if offset < names+2 || offset >= cod {
					t.Fatalf("out-of-table name offset %d", offset)
				}
				s, _, ok := bytes.Cut(image[offset:cod], []byte{0})
				if !ok {
					t.Fatalf("unterminated name at %d", offset)
				}
				return string(s)
			}
			roundEnd := -1
			var publicTargets []int
			var publicSlots []stockPublicAddress
			for i := publics; i < natives; i += 8 {
				publicTargets = append(publicTargets, int(read(image[i:])))
				publicSlots = append(publicSlots, stockPublicAddress{fileSlot: i, to: int(read(image[i:]))})
				if name(i) == "round_end" {
					roundEnd = int(read(image[i:]))
				}
			}
			nativeSlot := natives + 0x11*8
			if nativeSlot >= libraries || name(nativeSlot) != "format" {
				t.Fatal("expected the observed native operand to resolve to format")
			}
			code := image[cod:dat]
			at := bytes.Index(code, body)
			if at < 24 || at%4 != 0 || bytes.Count(code, body) != 1 || roundEnd < 0 ||
				roundEnd%4 != 0 || roundEnd >= at-24 || read(code[roundEnd:]) != 46 ||
				!bytes.Contains(code[roundEnd:at-24], allocCells) {
				t.Fatal("expected the public procedure, local allocation and exact first call sequence")
			}
			target := int(read(code[at-4:]))
			if !bytes.Equal(code[at-24:at-4], cells(3, playerIndex, 4, count, 64)) ||
				target < at+len(body) || target%4 != 0 || target > len(code)-len(exit) ||
				!bytes.Equal(code[target:target+len(exit)], exit) {
				t.Fatal("expected the loop guard to fall through to the pair or jump to its exit")
			}
			cip := read(image[28:])
			c := inspectStockCode(t, code, publicTargets, cip, (libraries-natives)/8)
			if cip != ^uint32(0) || len(publicTargets) != 22 || c.calls != 40 ||
				c.branches != 435 || c.switches != 1 || c.caseEdges != 4 || c.nativeCalls != 294 ||
				len(code)-c.padding != 36632 {
				t.Fatalf("unexpected stock address census: cip %#x, %d publics, %d calls, %d branches, %d switches, %d case edges, %d native calls, %d padding bytes",
					cip, len(publicTargets), c.calls, c.branches, c.switches, c.caseEdges, c.nativeCalls, c.padding)
			}
			if c.starts[at] != 92 || c.starts[at+8] != 3 || c.starts[at+16] != 36 ||
				c.starts[at+20] != 39 || c.starts[at-8] != 64 || c.targets[target] == 0 {
				t.Fatal("expected decoded body, guard and exit edge")
			}
			for pos := at; pos < at+20; pos += 4 {
				if c.targets[pos] != 0 {
					t.Fatalf("unexpected explicit code target %#x in the candidate", pos)
				}
			}
			logical := code[:len(code)-c.padding]
			checkStockZeroPushPlan(t, image, cod, len(logical), align, at, c, publicSlots)
			verifyStockDoDRewrite(t, image, o.rawEmission, align, at, c, publicSlots)
			if !bytes.Equal(before, image) {
				t.Fatal("planning and rewriting must not modify the compiled baseline")
			}
			if c.padding >= align || (len(logical)+align-1)/align*align != len(code) {
				t.Fatalf("unexpected CODE trailer: %d bytes at alignment %d", c.padding, align)
			}
			if unpadded == nil {
				unpadded = bytes.Clone(logical)
			} else if !bytes.Equal(unpadded, logical) {
				t.Fatal("expected byte-identical unpadded CODE")
			}
			t.Logf("stock DoD CODE addresses: %d publics, cip %#x, %d calls, %d branches, %d switches, %d case edges; %d native ordinals; %d padding bytes",
				len(publicTargets), read(image[28:]), c.calls, c.branches, c.switches, c.caseEdges, c.nativeCalls, c.padding)
			t.Logf("stock DoD round_end at %#x, zero-push body %#x, loop exit %#x, native format[%d], padded code %d bytes", roundEnd, at, target, 0x11, len(code))
		})
	}
}
