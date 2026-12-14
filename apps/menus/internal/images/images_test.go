package images

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"slices"
	"testing"

	"zazi.cool/menus/internal/images/imagestest"
)

func decodeJPEG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != "jpeg" {
		t.Fatalf("output is not a JPEG: %v %s", err, format)
	}
	return img
}

func size(img image.Image) [2]int { return [2]int{img.Bounds().Dx(), img.Bounds().Dy()} }

// near reports whether c is within 12 of (r, g, b) on every channel: JPEG is lossy.
func near(c color.Color, r, g, b uint8) bool {
	cr, cg, cb, _ := c.RGBA()
	d := func(x uint32, y uint8) bool { return max(int(x>>8), int(y))-min(int(x>>8), int(y)) <= 12 }
	return d(cr, r) && d(cg, g) && d(cb, b)
}

// CA4: a 4000 x 3000 JPEG carrying an EXIF GPS position gives a 1600 x 1200 photo and a
// 480 x 480 card, neither with an APP1 segment nor any EXIF data.
func TestCA4ShrinksAndDropsExif(t *testing.T) {
	data := imagestest.WithGPSExif(t, imagestest.JPEG(t, imagestest.Gradient(4000, 3000)))
	if !slices.Contains(markers(t, data), 0xE1) {
		t.Fatal("test input has no APP1 segment")
	}

	out, err := Process(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		data []byte
		want [2]int
	}{"full": {out.Full, [2]int{1600, 1200}}, "card": {out.Card, [2]int{480, 480}}} {
		if got := size(decodeJPEG(t, tc.data)); got != tc.want {
			t.Errorf("%s = %v, want %v", name, got, tc.want)
		}
		if slices.Contains(markers(t, tc.data), 0xE1) || bytes.Contains(tc.data, []byte("Exif")) {
			t.Errorf("%s still has EXIF data", name)
		}
	}
}

// CA4b: a square image is cropped to its centred 4:3 part; an image within 1 % of 4:3
// is kept whole.
func TestCA4bCropsToFourThirds(t *testing.T) {
	// 1000 x 1000, blue with a red band over the 125 top rows: the crop removes it. A PNG,
	// so that JPEG chroma subsampling does not blur the edge of the band.
	img := imagestest.Filled(1000, 1000, color.RGBA{0, 0, 255, 255})
	for y := range 125 {
		for x := range 1000 {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	out, err := Process(imagestest.PNG(t, img))
	if err != nil {
		t.Fatal(err)
	}
	full := decodeJPEG(t, out.Full)
	if got := size(full); got != [2]int{1000, 750} {
		t.Errorf("full = %v, want 1000x750", got)
	}
	if c := full.At(500, 0); !near(c, 0, 0, 255) {
		t.Errorf("top pixel = %v, want blue: the red band is not cropped", c)
	}
	if got := size(decodeJPEG(t, out.Card)); got != [2]int{480, 480} {
		t.Errorf("card = %v, want 480x480", got)
	}

	out, err = Process(imagestest.JPEG(t, imagestest.Gradient(1600, 1190)))
	if err != nil {
		t.Fatal(err)
	}
	if got := size(decodeJPEG(t, out.Full)); got != [2]int{1600, 1190} {
		t.Errorf("1600x1190 full = %v, want it kept whole", got)
	}
	if got := size(decodeJPEG(t, out.Card)); got != [2]int{480, 480} {
		t.Errorf("1600x1190 card = %v, want 480x480", got)
	}
}

func TestProcessCropsWideImagesAndKeepsSmallOnes(t *testing.T) {
	tests := []struct {
		name       string
		w, h       int
		full, card [2]int
	}{
		{"wide panorama", 4000, 1000, [2]int{1333, 1000}, [2]int{480, 480}},
		{"small 4:3", 400, 300, [2]int{400, 300}, [2]int{300, 300}},
		{"tall portrait", 3000, 4000, [2]int{1600, 1200}, [2]int{480, 480}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Process(imagestest.JPEG(t, imagestest.Gradient(tt.w, tt.h)))
			if err != nil {
				t.Fatal(err)
			}
			if got := size(decodeJPEG(t, out.Full)); got != tt.full {
				t.Errorf("full = %v, want %v", got, tt.full)
			}
			if got := size(decodeJPEG(t, out.Card)); got != tt.card {
				t.Errorf("card = %v, want %v", got, tt.card)
			}
		})
	}
}

// A transparent PNG becomes a JPEG, its transparency flattened on white.
func TestTransparentPNGBecomesJPEGOnWhite(t *testing.T) {
	img := imagestest.Filled(400, 300, color.NRGBA{0, 0, 0, 0})
	for y := 200; y < 300; y++ {
		for x := range 400 {
			img.Set(x, y, color.NRGBA{0, 128, 0, 255}) // an opaque green band at the bottom
		}
	}
	out, err := Process(imagestest.PNG(t, img))
	if err != nil {
		t.Fatal(err)
	}
	full := decodeJPEG(t, out.Full)
	if c := full.At(200, 100); !near(c, 255, 255, 255) {
		t.Errorf("transparent pixel = %v, want white", c)
	}
	if c := full.At(200, 250); !near(c, 0, 128, 0) {
		t.Errorf("opaque pixel = %v, want green", c)
	}
}

func TestProcessErrors(t *testing.T) {
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, imagestest.Filled(10, 10, color.White), nil); err != nil {
		t.Fatal(err)
	}
	valid := imagestest.JPEG(t, imagestest.Gradient(40, 30))
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"GIF", gifData.Bytes(), ErrFormat},
		{"WebP", append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 32)...), ErrFormat},
		{"text", []byte("ceci n'est pas une image"), ErrUnreadable},
		{"empty", nil, ErrUnreadable},
		{"truncated JPEG", valid[:len(valid)/2], ErrUnreadable},
		{"4001 px wide", imagestest.JPEG(t, imagestest.Filled(4001, 10, color.White)), ErrTooLarge},
		{"4001 px tall", imagestest.PNG(t, imagestest.Filled(10, 4001, color.White)), ErrTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Process(tt.data); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	// 4000 px is the limit itself: accepted.
	if _, err := Process(imagestest.PNG(t, imagestest.Filled(4000, 10, color.White))); err != nil {
		t.Errorf("4000 px: %v", err)
	}
}

// The box filter averages the source pixels each output pixel covers, by area.
func TestResizeAverages(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x, v := range []uint8{0, 90, 180} {
		src.SetRGBA(x, 0, color.RGBA{v, v, v, 255})
	}
	// 3 pixels into 2: the middle one is split in halves.
	// Left = (0 + 90/2) / 1.5 = 30; right = (90/2 + 180) / 1.5 = 150.
	got := resize(src, src.Bounds(), 2, 1)
	if got.Pix[0] != 30 || got.Pix[4] != 150 {
		t.Errorf("got %d %d, want 30 150", got.Pix[0], got.Pix[4])
	}

	// The same size copies the pixels unchanged.
	same := resize(src, src.Bounds(), 3, 1)
	if !bytes.Equal(same.Pix, src.Pix) {
		t.Errorf("same size = %v, want %v", same.Pix, src.Pix)
	}
}

func TestSpansGiveEachOutputPixelTheSameWeight(t *testing.T) {
	for _, tc := range [][2]int{{4000, 1600}, {3000, 480}, {1190, 1190}, {7, 3}} {
		n, m := tc[0], tc[1]
		total := make([]int, m)
		lasts := 0
		for _, parts := range spans(n, m) {
			for _, p := range parts {
				total[p.to] += p.weight
				if p.last {
					lasts++
				}
			}
		}
		for j, w := range total {
			if w != n {
				t.Fatalf("spans(%d, %d): output %d has weight %d, want %d", n, m, j, w, n)
			}
		}
		if lasts != m {
			t.Errorf("spans(%d, %d): %d outputs completed, want %d", n, m, lasts, m)
		}
	}
}

// markers lists the JPEG segment markers before the image data (start of scan).
func markers(t *testing.T, data []byte) []byte {
	t.Helper()
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		t.Fatal("not a JPEG")
	}
	var list []byte
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			t.Fatalf("bad marker at %d", i)
		}
		m := data[i+1]
		list = append(list, m)
		if m == 0xDA { // start of scan: entropy-coded data follows
			break
		}
		i += 2 + int(binary.BigEndian.Uint16(data[i+2:]))
	}
	return list
}
