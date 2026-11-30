package httpapi

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestSquareJPEG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 0, color.RGBA{B: 255, A: 255})
	var raw bytes.Buffer
	if err := png.Encode(&raw, src); err != nil {
		t.Fatal(err)
	}
	out, err := squareJPEG(raw.Bytes(), 512, 25_000_000)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 512 || cfg.Height != 512 {
		t.Fatalf("dimensions=%dx%d", cfg.Width, cfg.Height)
	}
}

func TestSquareJPEGRejectsOversizedDimensions(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var raw bytes.Buffer
	if err := png.Encode(&raw, src); err != nil {
		t.Fatal(err)
	}
	data := raw.Bytes()
	// IHDR data starts at byte 16: width, height are the first two uint32s.
	binary.BigEndian.PutUint32(data[16:20], 20000)
	binary.BigEndian.PutUint32(data[20:24], 20000)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	if _, err := squareJPEG(data, 512, 25_000_000); err == nil {
		t.Fatal("decoded an oversized image instead of rejecting its header")
	}
}
