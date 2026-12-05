package amxx

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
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
