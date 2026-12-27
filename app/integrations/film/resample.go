package film

import (
	"bytes"
	"math"
)

/*
Picture is an image of red, green and blue bytes, row by row.
*/
type Picture struct {
	Width  int
	Height int
	Pix    []byte
}

/*
NewPicture returns a black one.
*/
func NewPicture(width, height int) *Picture {
	return &Picture{Width: width, Height: height, Pix: make([]byte, width*height*3)}
}

/*
clone is a copy to draw on.
*/
func (p *Picture) clone() *Picture {
	return &Picture{Width: p.Width, Height: p.Height, Pix: bytes.Clone(p.Pix)}
}

/*
What a weight of one is.
*/
const (
	weightBits = 14
	weightOne  = 1 << weightBits
)

/*
taps are the source pixels one pixel is made of.
*/
type taps struct {
	from    int
	weights []int32
}

/*
kernel is the Catmull-Rom curve: sharp, with hardly any ringing on text.
*/
func kernel(x float64) float64 {
	x = math.Abs(x)

	switch {
	case x < 1:
		return 1.5*x*x*x - 2.5*x*x + 1
	case x < 2:
		return -0.5*x*x*x + 2.5*x*x - 4*x + 2
	default:
		return 0
	}
}

/*
tapsFor works out the source pixels for a row of n pixels that shows the
stretch of a source from one place to another.
*/
func tapsFor(n int, from, length float64, limit int) []taps {
	out := make([]taps, n)
	step := length / float64(n)
	wide := max(step, 1)

	for i := range out {
		center := from + (float64(i)+0.5)*step - 0.5
		first, last := int(math.Ceil(center-2*wide)), int(math.Floor(center+2*wide))

		weights := make([]float64, 0, last-first+1)
		sum := 0.0

		for p := first; p <= last; p++ {
			w := kernel((float64(p) - center) / wide)
			weights = append(weights, w)
			sum += w
		}

		out[i] = settled(first, weights, sum, limit)
	}

	return out
}

/*
settled makes weights whole numbers that add up to one, with what falls
off the picture's edge given to its last pixel.
*/
func settled(first int, weights []float64, sum float64, limit int) taps {
	from, last := max(first, 0), min(first+len(weights)-1, limit-1)
	out := taps{from: from, weights: make([]int32, last-from+1)}
	left := int32(weightOne)

	for i, w := range weights {
		v := int32(math.Round(w / sum * weightOne))
		out.weights[min(max(first+i, from), last)-from] += v
		left -= v
	}

	out.weights[len(out.weights)/2] += left

	return out
}

/*
clamp makes a weighted sum a byte again.
*/
func clamp(v int32) byte {
	return byte(min(max((v+weightOne/2)>>weightBits, 0), 255))
}

/*
scaled draws the part of a picture a view shows at a new size.
*/
func scaled(src *Picture, v view, width, height int) *Picture {
	perX, perY := float64(src.Width)/WindowWidth, float64(src.Height)/FilmedHeight

	return resampled(src, tapsFor(width, v.x*perX, v.width*perX, src.Width),
		tapsFor(height, v.y*perY, v.height()*perY, src.Height))
}

/*
resampled makes a picture of the source pixels its columns and rows are
made of.
*/
func resampled(src *Picture, across, down []taps) *Picture {
	width, height := len(across), len(down)
	top := down[0].from
	bottom := down[height-1].from + len(down[height-1].weights)
	half := NewPicture(width, bottom-top)

	for y := top; y < bottom; y++ {
		narrow(half.Pix[(y-top)*width*3:][:width*3], src.Pix[y*src.Width*3:][:src.Width*3], across)
	}

	out := NewPicture(width, height)
	sums := make([]int32, width*3)

	for y := range height {
		clear(sums)

		for i, w := range down[y].weights {
			row := half.Pix[(down[y].from-top+i)*width*3:][:width*3]
			for x := range sums {
				sums[x] += w * int32(row[x])
			}
		}

		row := out.Pix[y*width*3:][:width*3]
		for x := range row {
			row[x] = clamp(sums[x])
		}
	}

	return out
}

/*
narrow resamples one row.
*/
func narrow(dst, src []byte, across []taps) {
	for x, t := range across {
		var r, g, b int32

		at := src[t.from*3:][:len(t.weights)*3]
		for i, w := range t.weights {
			r += w * int32(at[i*3])
			g += w * int32(at[i*3+1])
			b += w * int32(at[i*3+2])
		}

		dst[x*3], dst[x*3+1], dst[x*3+2] = clamp(r), clamp(g), clamp(b)
	}
}
