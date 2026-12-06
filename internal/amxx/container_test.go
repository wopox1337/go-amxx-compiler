package amxx

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestWritePlugin(t *testing.T) {
	const codeSize = 60
	const memorySize = 16444
	image := make([]byte, codeSize+debugHeaderSize)
	binary.LittleEndian.PutUint32(image, codeSize)
	binary.LittleEndian.PutUint16(image[4:], amxMagic)
	binary.LittleEndian.PutUint16(image[8:], debugFlag)
	binary.LittleEndian.PutUint32(image[24:], memorySize)
	binary.LittleEndian.PutUint32(image[codeSize:], debugHeaderSize)
	binary.LittleEndian.PutUint16(image[codeSize+4:], debugMagic)

	var output bytes.Buffer
	if err := WritePlugin(&output, append(bytes.Clone(image), 0xff)); err != nil {
		t.Fatal(err)
	}
	data := output.Bytes()
	diskSize := uint32(len(data) - headerSize)
	wantHeader := [24]byte{
		'X', 'X', 'M', 'A', 0, 3, 1, 4,
		byte(diskSize), byte(diskSize >> 8), 0, 0,
		codeSize + debugHeaderSize, 0, 0, 0,
		0x3c, 0x40, 0, 0,
		headerSize, 0, 0, 0,
	}
	if !bytes.Equal(data[:headerSize], wantHeader[:]) {
		t.Fatalf("header = %x, want %x", data[:headerSize], wantHeader)
	}
	reader, err := zlib.NewReader(bytes.NewReader(data[headerSize:]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, image) {
		t.Fatalf("image = %x, want %x", got, image)
	}
}

func TestWritePluginRejectsTruncatedDebugImage(t *testing.T) {
	image := make([]byte, amxHeaderSize)
	binary.LittleEndian.PutUint32(image, amxHeaderSize)
	binary.LittleEndian.PutUint16(image[4:], amxMagic)
	binary.LittleEndian.PutUint16(image[8:], debugFlag)
	var output bytes.Buffer
	if err := WritePlugin(&output, image); err == nil || output.Len() != 0 {
		t.Fatalf("truncated image produced %d bytes with error %v", output.Len(), err)
	}
}

func TestWritePluginRejectsMalformedImages(t *testing.T) {
	cases := []struct {
		name   string
		offset int
		value  byte
	}{
		{"wrong magic", 4, 0},
		{"short image size", 0, 1},
		{"long image size", 0, 255},
		{"large memory size", 27, 128},
		{"wrong debug magic", amxHeaderSize + 4, 0},
		{"short debug size", amxHeaderSize, 1},
		{"long debug size", amxHeaderSize, 255},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			image := minimalAMX(true)
			image[tt.offset] = tt.value
			var written bytes.Buffer
			if err := WritePlugin(&written, image); err == nil || written.Len() > 0 {
				t.Fatalf("wrote %d bytes with error %v", written.Len(), err)
			}
		})
	}
}

func TestWritePluginPropagatesWriteErrors(t *testing.T) {
	want := errors.New("write failed")
	for _, failedWrite := range []int{1, 2} {
		writer := &failingWriter{failedWrite: failedWrite, err: want}
		if got := WritePlugin(writer, minimalAMX(false)); !errors.Is(got, want) {
			t.Errorf("write %d returned %v, want %v", failedWrite, got, want)
		}
	}
}

func FuzzWritePlugin(f *testing.F) {
	f.Add([]byte{})
	f.Add(minimalAMX(false)[:amxHeaderSize-1])
	f.Add(minimalAMX(false))
	f.Add(minimalAMX(true))
	f.Fuzz(func(t *testing.T, image []byte) {
		var written bytes.Buffer
		if err := WritePlugin(&written, image); err != nil {
			if written.Len() != 0 {
				t.Fatalf("rejected image wrote %d bytes", written.Len())
			}
			return
		}
		data := written.Bytes()
		if len(data) < headerSize || binary.LittleEndian.Uint32(data[8:12]) != uint32(len(data)-headerSize) {
			t.Fatal("incorrect compressed image length")
		}
		reader, err := zlib.NewReader(bytes.NewReader(data[headerSize:]))
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		uncompressed, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		if len(uncompressed) < amxHeaderSize || len(uncompressed) > len(image) ||
			len(uncompressed) != int(binary.LittleEndian.Uint32(data[12:16])) ||
			!bytes.Equal(uncompressed, image[:len(uncompressed)]) {
			t.Fatal("incorrect uncompressed AMX payload")
		}
	})
}

func minimalAMX(debug bool) []byte {
	image := make([]byte, amxHeaderSize)
	binary.LittleEndian.PutUint32(image, amxHeaderSize)
	binary.LittleEndian.PutUint16(image[4:], amxMagic)
	binary.LittleEndian.PutUint32(image[24:], 16384)
	if debug {
		binary.LittleEndian.PutUint16(image[8:], debugFlag)
		image = append(image, make([]byte, debugHeaderSize)...)
		binary.LittleEndian.PutUint32(image[amxHeaderSize:], debugHeaderSize)
		binary.LittleEndian.PutUint16(image[amxHeaderSize+4:], debugMagic)
	}
	return image
}

type failingWriter struct {
	failedWrite int
	err         error
}

func (w *failingWriter) Write(data []byte) (int, error) {
	w.failedWrite--
	if w.failedWrite == 0 {
		return 0, w.err
	}
	return len(data), nil
}
