/*
|--------------------------------------------------------------------------
| Drawing A Frame
|--------------------------------------------------------------------------
|
| Every frame is drawn from a moment alone, so frames can be drawn at the
| same time and two of the same moment only once. What moves is worked
| out to a part of a pixel: at sixty frames a second an edge that jumps
| from pixel to pixel is seen.
|
*/

package film

import (
	"bytes"
	"fmt"
	stdimage "image"
	"image/color"
	"image/draw"
	_ "image/png" // The pages are painted as PNGs.
	"math"
	"sync"
)

/*
How dark it gets around what is pointed at, the frame around that and
how far off it is, and the ring around a click, in the video's pixels
and the window's.
*/
const (
	darkens    = 0.22
	lightRoom  = 4
	lightRound = 9
	frameLine  = 4
	ringFrom   = 14
	ringGrows  = 46
	ringLine   = 4
	dips       = 0.14
	keeps      = 8
)

/*
Brush draws the frames of one video.
*/
type Brush struct {
	style Style
	/* The product by itself, and with the host beside it. */
	alone, beside setting
	/* What is behind a host who was cut out. */
	bare     *Picture
	accent   color.RGBA
	pointer  *stdimage.RGBA
	captions []*stdimage.RGBA

	slideBack *Picture
	/* What is behind the words of a panel. */
	panelBack *Picture
	slides    [][]*stdimage.RGBA

	mu   sync.Mutex
	kept []*zoomed
}

/*
setting is where the product is and what is around it.
*/
type setting struct {
	panel panel
	back  *Picture
}

/*
zoomed is a picture at the size and place it is shown, made once.
*/
type zoomed struct {
	src  *Picture
	view view
	wide int
	once sync.Once
	out  *Picture
}

/*
Painted are the pictures of a style's pages, as PNGs. Captions is empty
when they are not shown. Slides holds the parts of each slide, and
SlideBack what is behind them, both empty for a video without. PanelBack
is behind the ones in a panel beside the host. Beside is the back when
the host is beside the product and Bare the one without a product, both
empty for a video that needs none.
*/
type Painted struct {
	Back     []byte
	Beside   []byte
	Bare     []byte
	Pointer  []byte
	Captions [][]byte

	SlideBack []byte
	PanelBack []byte
	Slides    [][][]byte
}

/*
NewBrush returns a brush for a style that was checked.
*/
func NewBrush(s Style, p Painted) (*Brush, error) {
	accent, err := parse(s.Accent)
	if err != nil {
		return nil, err
	}

	b := &Brush{style: s, accent: accent}
	b.alone.panel, b.beside.panel = s.panel(), s.Beside().panel()

	for _, page := range []struct {
		to  **Picture
		png []byte
	}{
		{&b.alone.back, p.Back},
		{&b.beside.back, p.Beside},
		{&b.bare, p.Bare},
		{&b.slideBack, p.SlideBack},
		{&b.panelBack, p.PanelBack},
	} {
		if len(page.png) == 0 {
			continue
		}

		back, err := decoded(page.png)
		if err != nil {
			return nil, err
		}

		*page.to = opaque(back)
	}

	if b.pointer, err = decoded(p.Pointer); err != nil {
		return nil, err
	}

	if b.captions, err = layers(p.Captions); err != nil {
		return nil, err
	}

	for _, parts := range p.Slides {
		slide, err := layers(parts)
		if err != nil {
			return nil, err
		}

		b.slides = append(b.slides, slide)
	}

	return b, nil
}

/*
layers reads painted pages that are laid over the picture.
*/
func layers(pages [][]byte) ([]*stdimage.RGBA, error) {
	out := make([]*stdimage.RGBA, 0, len(pages))

	for _, p := range pages {
		img, err := decoded(p)
		if err != nil {
			return nil, err
		}

		out = append(out, trimmed(img))
	}

	return out, nil
}

/*
decoded reads a painted page.
*/
func decoded(png []byte) (*stdimage.RGBA, error) {
	src, _, err := stdimage.Decode(bytes.NewReader(png))
	if err != nil {
		return nil, fmt.Errorf("read a painted page: %w", err)
	}

	out := stdimage.NewRGBA(src.Bounds())
	draw.Draw(out, out.Rect, src, src.Bounds().Min, draw.Src)

	return out, nil
}

/*
opaque drops the alpha of a picture that has none.
*/
func opaque(src *stdimage.RGBA) *Picture {
	out := NewPicture(src.Rect.Dx(), src.Rect.Dy())
	for i := range out.Width * out.Height {
		copy(out.Pix[i*3:i*3+3], src.Pix[i*4:])
	}

	return out
}

/*
trimmed keeps the rows of a page that hold something.
*/
func trimmed(src *stdimage.RGBA) *stdimage.RGBA {
	from, to := src.Rect.Max.Y, src.Rect.Min.Y

	for y := src.Rect.Min.Y; y < src.Rect.Max.Y; y++ {
		row := src.Pix[src.PixOffset(0, y):][:src.Stride]
		if len(bytes.Trim(row, "\x00")) > 0 {
			from, to = min(from, y), y+1
		}
	}

	if to <= from {
		return stdimage.NewRGBA(stdimage.Rectangle{})
	}

	out := stdimage.NewRGBA(stdimage.Rect(src.Rect.Min.X, from, src.Rect.Max.X, to))
	copy(out.Pix, src.Pix[src.PixOffset(src.Rect.Min.X, from):])

	return out
}

/*
zoom returns a picture as a view shows it, made once for the frames that
follow each other with the same.
*/
func (b *Brush) zoom(src *Picture, v view, at panel) *Picture {
	b.mu.Lock()

	var z *zoomed

	for _, k := range b.kept {
		if k.src == src && k.view == v && k.wide == at.width {
			z = k
		}
	}

	if z == nil {
		z = &zoomed{src: src, view: v, wide: at.width}
		b.kept = append(b.kept, z)

		if len(b.kept) > keeps {
			b.kept = b.kept[1:]
		}
	}

	b.mu.Unlock()
	z.once.Do(func() { z.out = scaled(src, v, at.width, at.height) })

	return z.out
}

/*
product draws the recording with everything that is pointed out in it.
*/
func (b *Brush) product(m Moment, on setting, picture, under *Picture) *Picture {
	shown := b.zoom(picture, m.view, on.panel)
	product := shown.clone()

	if under != nil && m.blend < 1 {
		blend(product.Pix, b.zoom(under, m.view, on.panel).Pix, m.blend)
	}

	zoom := float64(on.panel.width) / m.view.width
	if m.dim > 0 {
		b.pointOut(product, m, zoom)
	}

	x, y := (m.x-m.view.x)*zoom, (m.y-m.view.y)*zoom
	if m.click >= 0 {
		b.ring(product, x, y, m.click)
	}

	b.mouse(product, x, y, 1-dips*m.press)

	out := on.back.clone()
	place(out, product, on.panel)

	return out
}

/*
blend mixes the picture before a cut into the one after it.
*/
func blend(dst, before []byte, k float64) {
	now := int32(k * 256)
	for i, v := range before {
		dst[i] = byte((int32(dst[i])*now + int32(v)*(256-now)) >> 8) //nolint:gosec // Between two bytes.
	}
}

/*
rounded is a box with round corners, by its middle.
*/
type rounded struct {
	x, y, halfWidth, halfHeight, radius float64
}

/*
edge is how far a point is outside of it, less than zero inside.
*/
func (r rounded) edge(x, y float64) float64 {
	dx, dy := math.Abs(x-r.x)-r.halfWidth+r.radius, math.Abs(y-r.y)-r.halfHeight+r.radius

	return math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - r.radius
}

/*
cover is how much of a pixel is inside, by how far its middle is from
the edge.
*/
func cover(distance float64) float64 { return min(max(0.5-distance, 0), 1) }

/*
mix lays a color over a pixel.
*/
func mix(px []byte, c color.RGBA, k float64) {
	for i, v := range [3]byte{c.R, c.G, c.B} {
		px[i] = byte(float64(px[i])*(1-k) + float64(v)*k + 0.5)
	}
}

/*
pointOut darkens everything but one element and draws a frame around it,
kept inside the window.
*/
func (b *Brush) pointOut(p *Picture, m Moment, zoom float64) {
	const inside = 5

	left, top := max(m.light.X, inside), max(m.light.Y, inside)
	right := min(m.light.X+m.light.Width, WindowWidth-inside)
	bottom := min(m.light.Y+m.light.Height, FilmedHeight-inside)

	r := rounded{
		x: ((left+right)/2 - m.view.x) * zoom, y: ((top+bottom)/2 - m.view.y) * zoom,
		halfWidth: ((right-left)/2 + lightRoom) * zoom, halfHeight: ((bottom-top)/2 + lightRoom) * zoom,
	}
	r.radius = min(lightRound*zoom, r.halfHeight, r.halfWidth)

	var dark [256]byte
	for i := range dark {
		dark[i] = byte(float64(i)*(1-darkens*m.dim) + 0.5)
	}

	for y := range p.Height {
		row := p.Pix[y*p.Width*3:][:p.Width*3]

		if math.Abs(float64(y)+0.5-r.y) <= r.halfHeight+frameLine {
			b.lightRow(row, float64(y)+0.5, r, lit{dark: &dark, strength: m.dim})

			continue
		}

		for i, v := range row {
			row[i] = dark[v]
		}
	}
}

/*
lit is how what is around a highlight looks: each byte darkened, and how
strong its frame is.
*/
type lit struct {
	dark     *[256]byte
	strength float64
}

/*
lightRow draws a highlight into a row that crosses it.
*/
func (b *Brush) lightRow(row []byte, y float64, r rounded, l lit) {
	for x := range len(row) / 3 {
		px := row[x*3 : x*3+3]
		d := r.edge(float64(x)+0.5, y)

		if out := 1 - cover(d); out > 0 {
			for i, v := range px {
				px[i] = byte(float64(v)*(1-out) + float64(l.dark[v])*out + 0.5)
			}
		}

		/* The line is outside of the edge, so it covers nothing of the element. */
		if line := cover(math.Abs(d-frameLine/2) - frameLine/2); line > 0 {
			mix(px, b.accent, line*l.strength)
		}
	}
}

/*
ring draws the circle that grows out of a click.
*/
func (b *Brush) ring(p *Picture, atX, atY, k float64) {
	radius, strength := ringFrom+ringGrows*smooth(k), 1-k
	reach := int(radius) + ringLine

	for y := max(int(atY)-reach, 0); y < min(int(atY)+reach+1, p.Height); y++ {
		for x := max(int(atX)-reach, 0); x < min(int(atX)+reach+1, p.Width); x++ {
			d := math.Hypot(float64(x)+0.5-atX, float64(y)+0.5-atY) - radius
			line := cover(math.Abs(d) - ringLine/2)

			if k := max(line, cover(d)*0.45) * strength; k > 0 {
				mix(p.Pix[(y*p.Width+x)*3:][:3], b.accent, k)
			}
		}
	}
}

/*
mouse draws the pointer with its tip on a point.
*/
func (b *Brush) mouse(p *Picture, atX, atY, size float64) {
	left, top := atX-pointerTip*size, atY-pointerTip*size
	per := 1 / size

	for y := max(int(top), 0); y < min(int(top+pointerHeight*size)+1, p.Height); y++ {
		for x := max(int(left), 0); x < min(int(left+pointerWidth*size)+1, p.Width); x++ {
			b.mousePixel(p.Pix[(y*p.Width+x)*3:][:3], (float64(x)-left)*per, (float64(y)-top)*per, per)
		}
	}
}

/*
mousePixel averages the fine pointer over one pixel of the video.
*/
func (b *Brush) mousePixel(px []byte, x, y, per float64) {
	var r, g, bl, a int

	for i := range pointerFine {
		for j := range pointerFine {
			fx := int(math.Floor((x + (float64(i)+0.5)/pointerFine*per) * pointerFine))
			fy := int(math.Floor((y + (float64(j)+0.5)/pointerFine*per) * pointerFine))

			if !(stdimage.Point{X: fx, Y: fy}).In(b.pointer.Rect) {
				continue
			}

			c := b.pointer.Pix[b.pointer.PixOffset(fx, fy):][:4]
			r, g, bl, a = r+int(c[0]), g+int(c[1]), bl+int(c[2]), a+int(c[3])
		}
	}

	const all = pointerFine * pointerFine

	for i, v := range [3]int{r, g, bl} {
		px[i] = byte(min((v+int(px[i])*(255*all-a)/255)/all, 255)) //nolint:gosec // Kept in range on this line.
	}
}

/*
place puts the product on what is behind it, with round corners.
*/
func place(out, product *Picture, p panel) {
	round := int(math.Ceil(p.radius))
	halfWidth, halfHeight := float64(p.width)/2, float64(p.height)/2
	shape := rounded{x: halfWidth, y: halfHeight, halfWidth: halfWidth, halfHeight: halfHeight, radius: p.radius}

	for y := range p.height {
		src := product.Pix[y*p.width*3:][:p.width*3]
		dst := out.Pix[((p.y+y)*out.Width+p.x)*3:][:p.width*3]
		from, to := 0, p.width

		if y < round || y >= p.height-round {
			from, to = round, p.width-round
		}

		copy(dst[from*3:to*3], src[from*3:to*3])

		for i := range from {
			for _, x := range [2]int{i, p.width - 1 - i} {
				k := cover(shape.edge(float64(x)+0.5, float64(y)+0.5))
				mix(dst[x*3:][:3], color.RGBA{R: src[x*3], G: src[x*3+1], B: src[x*3+2]}, k)
			}
		}
	}
}
