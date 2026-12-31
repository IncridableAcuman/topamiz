// Package imaging validates user-uploaded images and re-encodes them.
// Re-encoding strips all metadata (EXIF GPS location, camera serials),
// which matters for a platform where photos reveal where people live.
package imaging

import (
	"bufio"
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // register decoder
	"io"
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register decoder
)

var (
	ErrTooLarge    = errors.New("imaging: file too large")
	ErrUnsupported = errors.New("imaging: unsupported image type")
	ErrDimensions  = errors.New("imaging: image dimensions out of range")
)

// maxPixels guards against decompression bombs: 24 MP decodes to ~96 MB
// (RGBA), ~192 MB for a 16-bit PNG. decodeSlots bounds how many decodes run
// at once, so concurrent uploads cannot multiply that past the instance's RAM.
const maxPixels = 24_000_000

var decodeSlots = make(chan struct{}, 2)

var allowed = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

type Options struct {
	MaxBytes int64 // upload size limit
	MaxSide  int   // output is scaled to fit within MaxSide x MaxSide
	MinSide  int   // reject tiny images
	Quality  int   // JPEG quality
}

// Normalize reads at most opts.MaxBytes from r, verifies the content is a
// JPEG/PNG/WebP image (by magic bytes, not the client's Content-Type),
// scales it down and returns metadata-free JPEG bytes.
// Variant is one output size.
type Variant struct {
	MaxSide int
	Quality int
}

// Output is an encoded JPEG with its final dimensions.
type Output struct {
	Data          []byte
	Width, Height int
}

// Normalize validates an upload and re-encodes it as a single JPEG (see Process).
func Normalize(r io.Reader, opts Options) ([]byte, error) {
	out, err := Process(r, opts, []Variant{{MaxSide: opts.MaxSide, Quality: opts.Quality}})
	if err != nil {
		return nil, err
	}
	return out[0].Data, nil
}

// Process validates an upload (size, real type sniffed from bytes, pixel
// limits), decodes it once and renders each variant: scaled to fit, rotated
// upright per EXIF orientation, flattened on white and re-encoded as JPEG.
// Re-encoding drops all metadata, including GPS location.
func Process(r io.Reader, opts Options, variants []Variant) ([]Output, error) {
	data, err := io.ReadAll(io.LimitReader(r, opts.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > opts.MaxBytes {
		return nil, ErrTooLarge
	}
	if !allowed[http.DetectContentType(data)] {
		return nil, ErrUnsupported
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	if cfg.Width < opts.MinSide || cfg.Height < opts.MinSide || cfg.Width*cfg.Height > maxPixels {
		return nil, ErrDimensions
	}
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	o := exifOrientation(data)

	out := make([]Output, 0, len(variants))
	for _, v := range variants {
		img := orient(scaleToFit(src, v.MaxSide), o)
		var buf bytes.Buffer
		w := bufio.NewWriter(&buf)
		if err := jpeg.Encode(w, img, &jpeg.Options{Quality: v.Quality}); err != nil {
			return nil, err
		}
		if err := w.Flush(); err != nil {
			return nil, err
		}
		out = append(out, Output{Data: buf.Bytes(), Width: img.Bounds().Dx(), Height: img.Bounds().Dy()})
	}
	return out, nil
}

func scaleToFit(src image.Image, maxSide int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		// Still copy onto an opaque RGBA canvas so transparent PNGs get a white background.
		return flatten(src, w, h)
	}
	if w >= h {
		h = h * maxSide / w
		w = maxSide
	} else {
		w = w * maxSide / h
		h = maxSide
	}
	return flatten(src, max(w, 1), max(h, 1))
}

func flatten(src image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}
