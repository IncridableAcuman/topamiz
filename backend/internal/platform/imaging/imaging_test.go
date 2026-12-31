package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

var opts = Options{MaxBytes: 1 << 20, MaxSide: 256, MinSide: 16, Quality: 85}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, x%h, color.NRGBA{R: 200, A: 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNormalizeScalesAndReencodesAsJPEG(t *testing.T) {
	out, err := Normalize(bytes.NewReader(pngBytes(t, 1000, 500)), opts)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output is not JPEG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 256 || b.Dy() != 128 {
		t.Fatalf("unexpected size %v", b)
	}
}

func TestNormalizeStripsEXIF(t *testing.T) {
	var src bytes.Buffer
	_ = jpeg.Encode(&src, image.NewRGBA(image.Rect(0, 0, 64, 64)), nil)
	// Inject an APP1/Exif segment with a fake GPS marker right after SOI.
	payload := append([]byte("Exif\x00\x00"), []byte("GPS-41.55N-60.63E")...)
	seg := append([]byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	in := append(append([]byte{}, src.Bytes()[:2]...), append(seg, src.Bytes()[2:]...)...)
	if !bytes.Contains(in, []byte("GPS-41.55N")) {
		t.Fatal("test setup failed")
	}
	out, err := Normalize(bytes.NewReader(in), opts)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("Exif")) || bytes.Contains(out, []byte("GPS-41.55N")) {
		t.Fatal("metadata survived re-encoding")
	}
}

func TestNormalizeRejects(t *testing.T) {
	cases := map[string]struct {
		data []byte
		o    Options
		want error
	}{
		"not an image": {[]byte("<svg onload=alert(1)>"), opts, ErrUnsupported},
		"too large":    {pngBytes(t, 64, 64), Options{MaxBytes: 10, MaxSide: 256, MinSide: 16, Quality: 85}, ErrTooLarge},
		"too small":    {pngBytes(t, 8, 8), opts, ErrDimensions},
		"truncated":    {pngBytes(t, 64, 64)[:40], opts, ErrUnsupported},
	}
	for name, c := range cases {
		if _, err := Normalize(bytes.NewReader(c.data), c.o); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}
