package portrait

import (
	"image"
	"image/color"
	"image/gif"
	"slices"
)

const (
	// Browsers play frames shorter than 2/100s at 10/100s.
	minFrameDelay      = 2
	fallbackPoseDelay  = 10
	fullTextHoldDelay  = 100
	maxGifPaletteColor = 256
)

type typingTimeline struct {
	poses     int
	poseDelay int
	runes     int
	textDelay int
}

func newTypingTimeline(poses, poseDelay, runes, textDelay int) typingTimeline {
	if poseDelay <= 0 {
		poseDelay = fallbackPoseDelay
	}
	return typingTimeline{
		poses:     poses,
		poseDelay: max(poseDelay, minFrameDelay),
		runes:     runes,
		textDelay: max(textDelay, 0),
	}
}

func (t typingTimeline) duration() int {
	cycle := t.poses * t.poseDelay
	needed := t.runes*t.textDelay + fullTextHoldDelay
	return (needed + cycle - 1) / cycle * cycle
}

func (t typingTimeline) changePoints() []int {
	var points []int
	for at := t.poseDelay; at <= t.duration(); at += t.poseDelay {
		points = append(points, at)
	}
	for i := 1; i < t.runes; i++ {
		points = append(points, i*t.textDelay)
	}
	slices.Sort(points)
	return points
}

func (t typingTimeline) frameEnds() []int {
	var ends []int
	last := 0
	for _, at := range t.changePoints() {
		if at-last >= minFrameDelay {
			ends = append(ends, at)
			last = at
		}
	}
	return ends
}

func (t typingTimeline) poseAt(at int) int {
	return at / t.poseDelay % t.poses
}

func (t typingTimeline) visibleRunesAt(at int) int {
	if t.textDelay == 0 {
		return t.runes
	}
	return min(at/t.textDelay+1, t.runes)
}

func (p *Portrait) typingBalloonGif(portraits []*image.Paletted) *gif.GIF {
	text := []rune(p.opt.Text)
	timeline := newTypingTimeline(len(portraits), p.opt.Delay, len(text), p.opt.TextDelay)

	g := &gif.GIF{}
	start := 0
	for _, end := range timeline.frameEnds() {
		portrait := portraits[timeline.poseAt(end-1)]
		visible := string(text[:timeline.visibleRunesAt(end-1)])
		frame := toPaletted(p.drawBalloon(portrait, visible), portrait.Palette)
		appendGifFrame(g, frame, end-start)
		start = end
	}
	return g
}

func appendGifFrame(g *gif.GIF, img *image.Paletted, delay int) {
	g.Image = append(g.Image, img)
	g.Delay = append(g.Delay, delay)
	g.Disposal = append(g.Disposal, gif.DisposalPrevious)
}

func toPaletted(src *image.NRGBA, base color.Palette) *image.Paletted {
	dst := image.NewPaletted(src.Bounds(), slices.Clone(base))
	indexes := map[color.NRGBA]uint8{}
	for y := src.Rect.Min.Y; y < src.Rect.Max.Y; y++ {
		for x := src.Rect.Min.X; x < src.Rect.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			index, ok := indexes[c]
			if !ok {
				index = addPaletteColor(dst, c)
				indexes[c] = index
			}
			dst.SetColorIndex(x, y, index)
		}
	}
	return dst
}

func addPaletteColor(img *image.Paletted, c color.NRGBA) uint8 {
	nearest := img.Palette.Index(c)
	if sameColor(img.Palette[nearest], c) || len(img.Palette) >= maxGifPaletteColor {
		return uint8(nearest)
	}
	img.Palette = append(img.Palette, c)
	return uint8(len(img.Palette) - 1)
}

func sameColor(a, b color.Color) bool {
	return color.NRGBAModel.Convert(a) == color.NRGBAModel.Convert(b)
}
