// Package imagestest builds the test images of the images and server tests: encoded
// JPEG and PNG files, and a JPEG carrying an EXIF GPS position. Only tests import it.
package imagestest

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"
)

// Filled returns a w x h image of one colour.
func Filled(w, h int, c color.Color) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

// Gradient returns a w x h opaque image whose colour changes along both axes, closer
// to a photo than a flat colour.
func Gradient(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			i := img.PixOffset(x, y)
			img.Pix[i] = uint8(x * 255 / w)
			img.Pix[i+1] = uint8(y * 255 / h)
			img.Pix[i+2] = 128
			img.Pix[i+3] = 255
		}
	}
	return img
}

// JPEG encodes img as a JPEG file.
func JPEG(t testing.TB, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// PNG encodes img as a PNG file.
func PNG(t testing.TB, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// WithGPSExif inserts, right after the start marker of a JPEG file, an APP1 "Exif"
// segment whose GPS directory holds a position (48° 51' N, 2° 21' E), as a phone
// camera writes it.
func WithGPSExif(t testing.TB, jpegData []byte) []byte {
	t.Helper()
	if len(jpegData) < 2 || jpegData[0] != 0xFF || jpegData[1] != 0xD8 {
		t.Fatal("WithGPSExif: not a JPEG")
	}
	be := binary.BigEndian
	// A TIFF structure, big-endian ("MM"), offsets from its first byte:
	// header (8) | IFD0: 1 entry pointing to the GPS IFD (2+12+4) | GPS IFD: 4 entries
	// (2+4*12+4) | latitude and longitude, 3 rationals each (2*24).
	const ifd0, gpsIFD = 8, 8 + 18
	const lat = gpsIFD + 2 + 4*12 + 4
	const lon = lat + 24
	tiff := make([]byte, lon+24)
	copy(tiff, "MM\x00\x2a")
	be.PutUint32(tiff[4:], ifd0)

	entry := func(at int, tag, typ uint16, count, value uint32) {
		be.PutUint16(tiff[at:], tag)
		be.PutUint16(tiff[at+2:], typ)
		be.PutUint32(tiff[at+4:], count)
		be.PutUint32(tiff[at+8:], value)
	}
	const typeASCII, typeLong, typeRational = 2, 4, 5
	be.PutUint16(tiff[ifd0:], 1)
	entry(ifd0+2, 0x8825, typeLong, 1, gpsIFD) // GPSInfo

	be.PutUint16(tiff[gpsIFD:], 4)
	entry(gpsIFD+2, 1, typeASCII, 2, uint32('N')<<24)  // GPSLatitudeRef
	entry(gpsIFD+14, 2, typeRational, 3, lat)          // GPSLatitude
	entry(gpsIFD+26, 3, typeASCII, 2, uint32('E')<<24) // GPSLongitudeRef
	entry(gpsIFD+38, 4, typeRational, 3, lon)          // GPSLongitude
	for i, v := range []uint32{48, 1, 51, 1, 0, 1, 2, 1, 21, 1, 0, 1} {
		be.PutUint32(tiff[lat+4*i:], v)
	}

	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xFF, 0xE1, 0, 0}
	be.PutUint16(segment[2:], uint16(2+len(payload)))
	segment = append(segment, payload...)

	out := append([]byte{0xFF, 0xD8}, segment...)
	return append(out, jpegData[2:]...)
}
