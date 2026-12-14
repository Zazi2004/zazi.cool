// Package images turns an uploaded photo into the two JPEG sizes of a recipe (NF3):
// it checks the format and the dimensions, crops to 4:3, shrinks and re-encodes,
// which drops all metadata (EXIF, GPS position…). It does no I/O besides reading
// its input.
//
// Derived from apps/home/internal/images/images.go (itself from linktree): the
// format and size checks are the same, and a security fix in them must be carried
// over to the other copies. What differs here: always JPEG (transparency flattened on
// white), the 4:3 crop, two sizes, and a box-filter resize that reads the source one
// row at a time to fit the pod's 192 MiB (NF9).
package images

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // registers the PNG decoder with image.Decode
	"net/http"
	"strings"
)

const (
	// MaxInputSide bounds each side of the input (NF3): decoding a huge image would
	// use a lot of memory (about 64 MiB at 4000 x 4000).
	MaxInputSide = 4000
	// FullWidth and FullHeight bound the photo of the recipe page (4:3).
	FullWidth  = 1600
	FullHeight = 1200
	// CardSide bounds the square photo of the recipe cards.
	CardSide = 480
	// ratioTolerance: an image whose width/height is within 1 % of 4/3 is kept whole.
	ratioTolerance = 0.01

	jpegQuality = 85
)

var (
	// ErrFormat means the file is an image in another format than JPEG or PNG.
	ErrFormat = errors.New("unsupported image format")
	// ErrUnreadable means the file is not a readable image.
	ErrUnreadable = errors.New("unreadable image")
	// ErrTooLarge means a side of the image exceeds MaxInputSide.
	ErrTooLarge = errors.New("image too large")
)

// Size names one of the two sizes of a photo, as in GET /api/photos/{id}?size=.
type Size string

const (
	SizeFull Size = "full"
	SizeCard Size = "card"
)

// Photo is a processed photo, ready to be stored: two JPEG files.
type Photo struct {
	Full []byte // the recipe page: 4:3, at most FullWidth x FullHeight
	Card []byte // the recipe cards: square, at most CardSide x CardSide
}

// Process validates an uploaded JPEG or PNG and makes its two sizes. Errors are
// ErrFormat, ErrUnreadable, ErrTooLarge, or an encoding failure.
func Process(data []byte) (Photo, error) {
	src, err := decode(data)
	if err != nil {
		return Photo{}, err
	}

	crop := cropToFourThirds(src.Bounds())
	fw, fh := fit(crop.Dx(), crop.Dy(), FullWidth, FullHeight)
	full, err := encode(resize(src, crop, fw, fh))
	if err != nil {
		return Photo{}, err
	}

	// The card is the centred square of the 4:3 photo, its side the photo's height.
	side := crop.Dy()
	x0 := crop.Min.X + (crop.Dx()-side)/2
	square := image.Rect(x0, crop.Min.Y, x0+side, crop.Max.Y)
	cs := min(side, CardSide)
	card, err := encode(resize(src, square, cs, cs))
	if err != nil {
		return Photo{}, err
	}
	return Photo{Full: full, Card: card}, nil
}

// decode checks the header, then decodes the whole image.
func decode(data []byte) (image.Image, error) {
	// DecodeConfig only reads the header: dimensions are checked before the whole
	// image is decoded, which protects memory against "decompression bombs".
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") {
		return nil, unknownImageError(data)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrUnreadable
	}
	if cfg.Width > MaxInputSide || cfg.Height > MaxInputSide {
		return nil, ErrTooLarge
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnreadable
	}
	return src, nil
}

// unknownImageError tells another image format (GIF, WebP…: 415 for the API) from a
// file that is no readable image at all, a broken JPEG included (422). Only the JPEG
// and PNG decoders are registered, so the type is sniffed from the first bytes.
func unknownImageError(data []byte) error {
	kind := http.DetectContentType(data)
	if strings.HasPrefix(kind, "image/") && kind != "image/jpeg" && kind != "image/png" {
		return ErrFormat
	}
	return ErrUnreadable
}

// cropToFourThirds returns the centred 4:3 part of an image of bounds b, or b itself
// when its ratio is already within ratioTolerance of 4:3.
func cropToFourThirds(b image.Rectangle) image.Rectangle {
	w, h := b.Dx(), b.Dy()
	ratio := float64(w) / float64(h) / (4.0 / 3.0)
	switch {
	case ratio > 1+ratioTolerance: // too wide: keep the full height
		cw := h * 4 / 3
		x0 := b.Min.X + (w-cw)/2
		return image.Rect(x0, b.Min.Y, x0+cw, b.Max.Y)
	case ratio < 1-ratioTolerance: // too tall: keep the full width
		ch := w * 3 / 4
		y0 := b.Min.Y + (h-ch)/2
		return image.Rect(b.Min.X, y0, b.Max.X, y0+ch)
	default:
		return b
	}
}

// fit returns the size of a w x h image shrunk, keeping its ratio, to fit in
// maxW x maxH. A smaller image keeps its size: photos are never enlarged.
func fit(w, h, maxW, maxH int) (int, int) {
	if w <= maxW && h <= maxH {
		return w, h
	}
	// Scale by the tighter of the two bounds; integer maths keeps it exact.
	if w*maxH >= h*maxW {
		return maxW, max(1, (h*maxW+w/2)/w)
	}
	return max(1, (w*maxH+h/2)/h), maxH
}

func encode(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}
	return buf.Bytes(), nil
}
