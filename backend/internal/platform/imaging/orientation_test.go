package imaging

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// jpegWithOrientation builds a 200x100 JPEG whose left half is red, with an
// EXIF APP1 segment carrying the given orientation.
func jpegWithOrientation(t *testing.T, o uint16) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			c := color.RGBA{0, 0, 255, 255}
			if x < 100 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	var enc bytes.Buffer
	if err := jpeg.Encode(&enc, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	// TIFF (big endian): header, IFD with one entry 0x0112 SHORT = o.
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint16(tiff[18:], o)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	seg = append(seg, payload...)
	b := enc.Bytes()
	return append(append(append([]byte{}, b[:2]...), seg...), b[2:]...)
}

func TestExifOrientationIsRead(t *testing.T) {
	for _, o := range []uint16{1, 3, 6, 8} {
		if got := exifOrientation(jpegWithOrientation(t, o)); got != int(o) {
			t.Errorf("orientation %d read as %d", o, got)
		}
	}
	if exifOrientation([]byte("not a jpeg")) != 1 {
		t.Error("garbage must read as 1")
	}
}

func TestProcessRotatesPhonePhotosUpright(t *testing.T) {
	out, err := Process(bytes.NewReader(jpegWithOrientation(t, 6)), Options{MaxBytes: 1 << 20, MinSide: 16}, []Variant{{MaxSide: 400, Quality: 90}, {MaxSide: 50, Quality: 80}})
	if err != nil {
		t.Fatal(err)
	}
	full := out[0]
	if full.Width != 100 || full.Height != 200 {
		t.Fatalf("rotate 90 CW should give 100x200, got %dx%d", full.Width, full.Height)
	}
	img, err := jpeg.Decode(bytes.NewReader(full.Data))
	if err != nil {
		t.Fatal(err)
	}
	// The red left half ends up on top after a 90° clockwise rotation.
	if r, _, bl, _ := img.At(50, 40).RGBA(); r>>8 < 200 || bl>>8 > 60 {
		t.Fatalf("top should be red, got r=%d b=%d", r>>8, bl>>8)
	}
	if r, _, bl, _ := img.At(50, 160).RGBA(); bl>>8 < 200 || r>>8 > 60 {
		t.Fatalf("bottom should be blue, got r=%d b=%d", r>>8, bl>>8)
	}
	if out[1].Width != 25 || out[1].Height != 50 {
		t.Fatalf("thumb should be 25x50, got %dx%d", out[1].Width, out[1].Height)
	}
}
