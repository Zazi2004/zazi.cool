package images

import (
	"image"
	"image/draw"
)

// resize returns the part r of src, flattened on white and shrunk to w x h (never
// larger than r). Each output pixel is the average of the source pixels it covers, in
// proportion to the area covered (a box filter): it keeps the detail of a photo
// without the aliasing of a nearest or bilinear sample.
//
// Why not golang.org/x/image/draw: its high-quality scalers allocate a buffer of
// 32 bytes per output column and source row, about 150 MiB for 4000 x 3000 into
// 1600 x 1200, more than the pod's memory (NF9). Here the source is read one row at a
// time: memory is the output plus a few rows.
func resize(src image.Image, r image.Rectangle, w, h int) *image.RGBA {
	xs := spans(r.Dx(), w)
	ys := spans(r.Dy(), h)
	// Every output pixel collects a total weight of r.Dx() * r.Dy() (see spans).
	norm := 1 / float64(r.Dx()*r.Dy())

	out := image.NewRGBA(image.Rect(0, 0, w, h))
	row := image.NewRGBA(image.Rect(0, 0, r.Dx(), 1)) // one source row, as RGBA
	line := make([]float64, 3*w)                      // that row shrunk to w pixels (R, G, B)
	acc := make([]float64, 3*w)                       // the output row being summed

	for y, yParts := range ys {
		// White first, then the source drawn over it: transparent pixels become white
		// (JPEG has no transparency). image/draw converts any image type to RGBA, with
		// fast paths for the decoded JPEG (YCbCr) and PNG (RGBA, NRGBA) types.
		draw.Draw(row, row.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(row, row.Bounds(), src, image.Pt(r.Min.X, r.Min.Y+y), draw.Over)

		clear(line)
		for x, xParts := range xs {
			px := row.Pix[4*x : 4*x+3]
			for _, p := range xParts {
				for c := range 3 {
					line[3*p.to+c] += float64(px[c]) * float64(p.weight)
				}
			}
		}

		for _, p := range yParts {
			for i, v := range line {
				acc[i] += v * float64(p.weight)
			}
			if p.last {
				writeRow(out, p.to, acc, norm)
				clear(acc)
			}
		}
	}
	return out
}

// writeRow stores the summed output row y, divided by the total weight, into out.
func writeRow(out *image.RGBA, y int, acc []float64, norm float64) {
	pix := out.Pix[y*out.Stride:]
	for x := range len(acc) / 3 {
		for c := range 3 {
			pix[4*x+c] = uint8(min(255, acc[3*x+c]*norm+0.5))
		}
		pix[4*x+3] = 255
	}
}

// part is the share of one source pixel that falls into output pixel to.
type part struct {
	to     int
	weight int
	last   bool // the source pixel ends output pixel to: it is complete
}

// spans maps n source pixels onto m output pixels (m <= n) along one axis. In a unit
// where a source pixel is m long and an output pixel n long, both rows measure n*m,
// so every length is an integer: source pixel i covers [i*m, (i+1)*m) and output
// pixel j covers [j*n, (j+1)*n). A source pixel is shorter than an output pixel, so
// it falls into one output pixel or straddles two. Each output pixel gets a total
// weight of n.
func spans(n, m int) [][]part {
	out := make([][]part, n)
	for i := range n {
		start, end := i*m, (i+1)*m
		j := start / n
		if boundary := (j + 1) * n; end > boundary {
			out[i] = []part{
				{to: j, weight: boundary - start, last: true},
				{to: j + 1, weight: end - boundary, last: end == (j+2)*n},
			}
			continue
		}
		out[i] = []part{{to: j, weight: end - start, last: end == (j+1)*n}}
	}
	return out
}
