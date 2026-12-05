// Package amxx writes the compressed plugin container used by AMX Mod X.
package amxx

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"math"
)

const (
	containerMagic = 0x414d5858
	version        = 0x0300
	headerSize     = 24

	amxHeaderSize   = 56
	amxMagic        = 0xf1e0
	debugFlag       = 0x02
	debugHeaderSize = 22
	debugMagic      = 0xf1ef
)

// WritePlugin writes a version 0x0300 container for one 32-bit AMX image,
// including its debug information when present.
func WritePlugin(w io.Writer, image []byte) error {
	image, memorySize, err := imageSections(image)
	if err != nil {
		return err
	}

	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(image); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if compressed.Len() > math.MaxInt32 {
		return errors.New("compressed AMX image is too large")
	}

	var header [headerSize]byte
	binary.LittleEndian.PutUint32(header[0:4], containerMagic)
	binary.LittleEndian.PutUint16(header[4:6], version)
	header[6] = 1 // number of images
	header[7] = 4 // cell size in bytes
	binary.LittleEndian.PutUint32(header[8:12], uint32(compressed.Len()))
	binary.LittleEndian.PutUint32(header[12:16], uint32(len(image)))
	binary.LittleEndian.PutUint32(header[16:20], memorySize)
	binary.LittleEndian.PutUint32(header[20:24], headerSize)

	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	_, err = compressed.WriteTo(w)
	return err
}

func imageSections(image []byte) ([]byte, uint32, error) {
	if len(image) < amxHeaderSize || binary.LittleEndian.Uint16(image[4:6]) != amxMagic {
		return nil, 0, errors.New("invalid AMX image header")
	}

	size := uint64(binary.LittleEndian.Uint32(image[0:4]))
	memorySize := binary.LittleEndian.Uint32(image[24:28])
	if size < amxHeaderSize || size > uint64(len(image)) || memorySize > math.MaxInt32 {
		return nil, 0, errors.New("invalid AMX image size")
	}
	if binary.LittleEndian.Uint16(image[8:10])&debugFlag != 0 {
		debug := image[size:]
		if len(debug) < debugHeaderSize || binary.LittleEndian.Uint16(debug[4:6]) != debugMagic {
			return nil, 0, errors.New("invalid AMX debug header")
		}
		debugSize := binary.LittleEndian.Uint32(debug[0:4])
		if debugSize < debugHeaderSize || uint64(debugSize) > uint64(len(debug)) {
			return nil, 0, errors.New("invalid AMX debug size")
		}
		size += uint64(debugSize)
	}
	if size > math.MaxInt32 {
		return nil, 0, errors.New("AMX image is too large")
	}
	return image[:size], memorySize, nil
}
