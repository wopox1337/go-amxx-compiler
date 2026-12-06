package pawnfmt

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"testing"
)

// Read just the pinned reference's one-image AMXX container. Compare the full
// executable and every debug record; only legacy #922 surplus may be omitted.
func meaningfulStockPayload(t *testing.T, data []byte) ([]byte, uint32, bool) {
	t.Helper()
	le := binary.LittleEndian
	const header, amxHeader, debugHeader, maxFixture = 24, 56, 22, 16 << 20
	if len(data) < header || le.Uint32(data) != 0x414d5858 || le.Uint16(data[4:]) != 0x0300 ||
		data[6] != 1 || data[7] != 4 || le.Uint32(data[20:]) != header ||
		uint64(le.Uint32(data[8:])) != uint64(len(data)-header) {
		t.Fatal("invalid fixture AMXX header")
	}
	r, err := zlib.NewReader(bytes.NewReader(data[header:]))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	p, err := io.ReadAll(io.LimitReader(r, maxFixture+1))
	if err != nil {
		t.Fatal(err)
	}
	if len(p) < amxHeader || len(p) > maxFixture || uint64(le.Uint32(data[12:])) != uint64(len(p)) ||
		le.Uint16(p[4:]) != 0xf1e0 {
		t.Fatal("invalid fixture AMX image")
	}
	memory := le.Uint32(data[16:])
	size := uint64(le.Uint32(p))
	if size < amxHeader || size > uint64(len(p)) {
		t.Fatal("invalid fixture AMX image length")
	}
	if le.Uint16(p[8:])&2 == 0 {
		if size != uint64(len(p)) {
			t.Fatal("trailing bytes in a non-debug fixture image")
		}
		return p, memory, false
	}
	b := p[size:]
	if len(b) < debugHeader || uint64(le.Uint32(b)) != uint64(len(b)) || le.Uint16(b[4:]) != 0xf1ef {
		t.Fatal("invalid fixture debug header")
	}
	count := func(i int) int { return int(le.Uint16(b[10+i*2:])) }
	offset := debugHeader
	consume := func(n int) {
		if n > len(b)-offset {
			t.Fatal("truncated fixture debug record")
		}
		offset += n
	}
	name := func(header int) {
		consume(header)
		end := bytes.IndexByte(b[offset:], 0)
		if end < 0 {
			t.Fatal("unterminated name in fixture debug record")
		}
		consume(end + 1)
	}
	for i := 0; i < count(0); i++ {
		name(4)
	} // File address and name.
	consume(8 * count(1)) // Source lines, each an address and a line number.
	for i := 0; i < count(2); i++ {
		if len(b)-offset < 18 {
			t.Fatal("truncated fixture debug symbol")
		}
		dims := int(le.Uint16(b[offset+16:]))
		name(18)
		consume(6 * dims)
	}
	for i := 0; i < count(3); i++ {
		name(2)
	} // Tags.
	for i := 0; i < count(4); i++ {
		name(6)
	} // Automata.
	for i := 0; i < count(5); i++ {
		name(4)
	} // States.
	return p[:int(size)+offset], memory, true
}
