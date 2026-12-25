package film

import (
	"math"
)

/*
A picture of a host who is cut out was filmed in front of plain green. How
green a pixel is, next to that wall, tells how much of it is the wall:
below keyFrom nothing, above keyFull all of it. A picture that is not
greener than keyLeast in its corners has no wall.
*/
const (
	keyFrom  = 0.04
	keyFull  = 0.5
	keyLeast = 40.0
	/* The corner of the picture the wall is measured in, in pixels. */
	keyCorner = 24
)

/*
host is the footage a frame shows of the host, melted from the reel
before where one takes over from another.
*/
func (p Pictures) host(h hosting) *Picture {
	if p.HostBefore == nil || h.melted >= 1 {
		return p.Host
	}

	out := p.Host.clone()
	blend(out.Pix, p.HostBefore.Pix, h.melted)

	return out
}

/*
tableau is what is on, with its clip, and the host with their footage.
*/
type tableau struct {
	show    Show
	clip    *Picture
	host    hosting
	footage *Picture
}

/*
staged draws what is on together with the host.
*/
func (b *Brush) staged(m Moment, p Pictures, t tableau) *Picture {
	cutOut, h, footage := b.style.Staging == StagingFront, t.host, t.footage

	switch {
	case footage == nil:
		return b.scene(m, t.show, p, t.clip)
	case h.fills() && h.to == HostNear:
		return cropped(footage, h.frame(b.style), [4]int{0, 0, Width, Height})
	case h.fills() && !cutOut:
		return footage.clone()
	case h.fills():
		out := b.bare.clone()
		b.present(out, footage, h)

		return out
	}

	out := b.scene(m, t.show, p, t.clip)
	if cutOut && h.moved < 1 {
		/* Nothing hides the product as it comes, so it comes in slowly. */
		k := h.moved
		if h.to == HostFull {
			k = 1 - k
		}

		blend(out.Pix, b.bare.Pix, k)
	}

	b.present(out, footage, h)

	return out
}

/*
placed is where the host is on their way, in parts of a pixel, with how
close and how far down the picture of them is.
*/
type placed struct {
	Box

	radius, close, down float64
}

/*
frame is where the host is on their way in this style.
*/
func (h hosting) frame(s Style) placed {
	a, b, k := s.hostAt(h.from), s.hostAt(h.to), h.moved
	between := func(from, to float64) float64 { return from*(1-k) + to*k }

	radius := between(a.radius, b.radius)

	/* Corners are round as soon as they leave the edges of the picture. */
	switch {
	case h.from == h.to:
	case h.from == HostFull:
		radius = b.radius * min(4*k, 1)
	case h.to == HostFull:
		radius = a.radius * min(4*(1-k), 1)
	}

	return placed{
		Box: Box{
			X: between(float64(a.x), float64(b.x)), Y: between(float64(a.y), float64(b.y)),
			Width: between(float64(a.width), float64(b.width)), Height: between(float64(a.height), float64(b.height)),
		},
		radius: radius, close: between(a.close, b.close), down: between(a.down, b.down),
	}
}

/*
present draws the host over what is beside them.
*/
func (b *Brush) present(out, footage *Picture, h hosting) {
	area := h.frame(b.style)
	left, top := max(int(math.Floor(area.X)), 0), max(int(math.Floor(area.Y)), 0)
	right := min(int(math.Ceil(area.X+area.Width)), out.Width)
	bottom := min(int(math.Ceil(area.Y+area.Height)), out.Height)
	picture := cropped(footage, area, [4]int{left, top, right - left, bottom - top})

	if b.style.Staging == StagingFront {
		cutOut(out, picture, [2]int{left, top}, wall(footage))

		return
	}

	shape := rounded{
		x: area.X + area.Width/2, y: area.Y + area.Height/2,
		halfWidth: area.Width / 2, halfHeight: area.Height / 2, radius: area.radius,
	}

	/* The card at rest beside the product has its shadow painted behind it. */
	if b.style.Staging != StagingPanel && (h.moved < 1 || h.to != HostBeside) {
		shade(out, shape)
	}

	round := int(math.Ceil(area.radius)) + 1

	for y := top; y < bottom; y++ {
		src := picture.Pix[(y-top)*picture.Width*3:][:picture.Width*3]
		dst := out.Pix[(y*out.Width+left)*3:][:picture.Width*3]
		edge := 1

		if y < top+round || y >= bottom-round {
			edge = round
		}

		copy(dst[edge*3:len(dst)-edge*3], src[edge*3:])

		for i := range edge {
			for _, x := range [2]int{i, picture.Width - 1 - i} {
				k := cover(shape.edge(float64(left+x)+0.5, float64(y)+0.5))
				blendPixel(dst[x*3:][:3], src[x*3:][:3], k)
			}
		}
	}
}

/*
blendPixel lays a pixel over another.
*/
func blendPixel(dst, src []byte, k float64) {
	for i, v := range src {
		dst[i] = byte(float64(dst[i])*(1-k) + float64(v)*k + 0.5)
	}
}

/*
greenness is how much greener than red or blue a pixel is.
*/
func greenness(px []byte) float64 { return float64(px[1]) - float64(max(px[0], px[2])) }

/*
wall is the color of the wall behind the host, measured in both upper
corners, where nobody is.
*/
func wall(p *Picture) [3]float64 {
	var sum [3]float64

	count := 0.0

	for y := range min(keyCorner, p.Height) {
		for x := range min(keyCorner, p.Width/2) {
			for _, at := range [2]int{x, p.Width - 1 - x} {
				for i := range sum {
					sum[i] += float64(p.Pix[(y*p.Width+at)*3+i])
				}

				count++
			}
		}
	}

	for i := range sum {
		sum[i] /= count
	}

	return sum
}

/*
cutOut lays a picture without its green wall over another. Where a pixel
is a part of the wall, such as between hairs, that part is taken out of
its color too, or the host would have a green rim.
*/
func cutOut(out, picture *Picture, at [2]int, wall [3]float64) {
	green := wall[1] - max(wall[0], wall[2])

	/* Without a wall there is nothing to cut away. */
	if green < keyLeast {
		green = math.Inf(1)
	}

	for y := range picture.Height {
		src := picture.Pix[y*picture.Width*3:][:picture.Width*3]
		dst := out.Pix[((at[1]+y)*out.Width+at[0])*3:][:picture.Width*3]

		for x := 0; x < len(src); x += 3 {
			px := src[x : x+3]
			share := greenness(px) / green
			solid := 1 - min(max((share-keyFrom)/(keyFull-keyFrom), 0), 1)

			if solid > 0 {
				clean := without(px, wall, share)
				blendPixel(dst[x:x+3], clean[:], solid)
			}
		}
	}
}

/*
without is the color of a pixel when the share of the wall in it is gone.
*/
func without(px []byte, wall [3]float64, share float64) [3]byte {
	out := [3]byte(px)
	if share <= 0 {
		return out
	}

	share = min(share, keyFull)
	for i := range out {
		out[i] = byte(min(max((float64(px[i])-share*wall[i])/(1-share), 0), 255))
	}

	out[1] = min(out[1], max(out[0], out[2]))

	return out
}

/*
shade darkens what is close around a shape, the more the closer.
*/
func shade(out *Picture, shape rounded) {
	left, right := int(shape.x-shape.halfWidth)-shadowReach, int(shape.x+shape.halfWidth)+shadowReach
	top, bottom := int(shape.y-shape.halfHeight)-shadowReach, int(shape.y+shape.halfHeight)+shadowReach
	inner := int(shape.radius) + 1

	for y := max(top, 0); y < min(bottom, out.Height); y++ {
		row := out.Pix[y*out.Width*3:][:out.Width*3]
		across := y >= top+shadowReach+inner && y < bottom-shadowReach-inner

		for x := max(left, 0); x < min(right, out.Width); x++ {
			/* The middle of a row is under the shape. */
			if across && x == left+shadowReach+inner {
				x = max(x, right-shadowReach-inner)
			}

			d := shape.edge(float64(x)+0.5, float64(y)+0.5)
			if d <= -1 || d >= shadowReach {
				continue
			}

			far := 1 - max(d, 0)/shadowReach
			for i, v := range row[x*3 : x*3+3] {
				row[x*3+i] = byte(float64(v)*(1-shadowDark*far*far) + 0.5)
			}
		}
	}
}

/*
cropped fills an area with a part of a picture, so many times closer than
all of it and around a point so far down, and returns what of that is in
a box of pixels: left, top, width and height.
*/
func cropped(src *Picture, area placed, in [4]int) *Picture {
	per := min(float64(src.Width)/area.Width, float64(src.Height)/area.Height) / area.close
	fromX := (float64(src.Width) - area.Width*per) / 2
	fromY := min(max(float64(src.Height)*area.down-area.Height*per/2, 0), float64(src.Height)-area.Height*per)
	width, height := in[2], in[3]

	return resampled(src,
		tapsFor(width, fromX+(float64(in[0])-area.X)*per, float64(width)*per, src.Width),
		tapsFor(height, fromY+(float64(in[1])-area.Y)*per, float64(height)*per, src.Height))
}
