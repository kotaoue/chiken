package portrait

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func typingOptions(out *bytes.Buffer) Options {
	return Options{
		Size:            64,
		BaseSize:        32,
		Multiple:        2,
		Style:           "basic-tiptoe-basic-tiptoe-basic-jump",
		Theme:           WhiteTheme,
		BackgroundColor: &color.RGBA{},
		Format:          "gif",
		Delay:           64,
		Output:          out,
		Text:            "Cock a doodle doo!",
		TextDelay:       10,
		Balloon:         true,
	}
}

func encodeTypingGif(t *testing.T, edit func(*Options)) *gif.GIF {
	t.Helper()
	out := &bytes.Buffer{}
	opt := typingOptions(out)
	edit(&opt)
	require.NoError(t, NewPortrait(opt).Encode())
	g, err := gif.DecodeAll(out)
	require.NoError(t, err)
	return g
}

func TestTypingTimeline_LoopsOnWholePoseCycles(t *testing.T) {
	assert.Equal(t, 384, newTypingTimeline(6, 64, 18, 10).duration())
	assert.Equal(t, 768, newTypingTimeline(6, 64, 40, 10).duration())
}

func TestTypingTimeline_FrameEnds(t *testing.T) {
	for _, tl := range []typingTimeline{
		newTypingTimeline(6, 64, 18, 10),
		newTypingTimeline(2, 33, 30, 8),
		newTypingTimeline(1, 0, 5, 1),
		newTypingTimeline(3, 1, 5, 1),
		newTypingTimeline(2, 16, 5, -1),
	} {
		ends := tl.frameEnds()
		last := 0
		for _, end := range ends {
			assert.GreaterOrEqual(t, end-last, minFrameDelay, "%+v", tl)
			last = end
		}
		assert.Equal(t, tl.duration(), last, "%+v", tl)
		assert.Equal(t, tl.runes, tl.visibleRunesAt(last-1), "%+v", tl)
	}
}

func TestTypingTimeline_StateAt(t *testing.T) {
	tl := newTypingTimeline(6, 64, 18, 10)
	assert.Equal(t, 1, tl.visibleRunesAt(0))
	assert.Equal(t, 1, tl.visibleRunesAt(9))
	assert.Equal(t, 2, tl.visibleRunesAt(10))
	assert.Equal(t, 18, tl.visibleRunesAt(383))
	assert.Equal(t, 0, tl.poseAt(63))
	assert.Equal(t, 1, tl.poseAt(64))
	assert.Equal(t, 5, tl.poseAt(383))
}

func TestPortrait_EncodeTypingGif(t *testing.T) {
	g := encodeTypingGif(t, func(*Options) {})

	assert.Equal(t, 384, sum(g.Delay))
	assert.Equal(t, 0, g.LoopCount)
	for _, img := range g.Image {
		assert.Equal(t, g.Image[0].Bounds(), img.Bounds(), "balloon size should not change while typing")
	}
	assert.Greater(t, countDark(g.Image[len(g.Image)-1]), countDark(g.Image[0]), "text should grow")

	_, _, _, alpha := g.Image[0].At(g.Config.Width-1, g.Config.Height-1).RGBA()
	assert.Zero(t, alpha, "background should stay transparent")
}

func countDark(img *image.Paletted) int {
	count := 0
	for y := 0; y < img.Rect.Max.Y; y++ {
		for x := 64; x < img.Rect.Max.X; x++ {
			if sameColor(img.At(x, y), color.Black) {
				count++
			}
		}
	}
	return count
}

func TestPortrait_EncodeTypingGif_NoTextDelayShowsFullText(t *testing.T) {
	g := encodeTypingGif(t, func(o *Options) { o.TextDelay = 0 })

	assert.Len(t, g.Image, 6)
	assert.Equal(t, countDark(g.Image[5]), countDark(g.Image[0]))
}

func TestPortrait_EncodeGif_MatchesPngColors(t *testing.T) {
	opt := typingOptions(nil)
	opt.TextFontSize = 20
	p := NewPortrait(opt)
	portrait, err := p.draw("basic", WhiteTheme, "")
	require.NoError(t, err)

	want := p.drawBalloon(portrait, opt.Text)
	got := toPaletted(want, portrait.Palette)
	for y := 0; y < want.Rect.Max.Y; y++ {
		for x := 0; x < want.Rect.Max.X; x++ {
			require.True(t, sameColor(want.At(x, y), got.At(x, y)), "x=%d y=%d", x, y)
		}
	}
}

func TestToPaletted_LimitsPalette(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	for i := 0; i < 400; i++ {
		src.Set(i%20, i/20, color.NRGBA{R: uint8(i), G: uint8(i / 2), A: 255})
	}
	got := toPaletted(src, color.Palette{color.White})
	assert.Len(t, got.Palette, maxGifPaletteColor)
}

func TestPortrait_EncodeGif_OverwritesLongerFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "typing.gif")
	require.NoError(t, os.WriteFile(path, make([]byte, 1<<20), 0o644))

	want := &bytes.Buffer{}
	require.NoError(t, NewPortrait(typingOptions(want)).Encode())

	opt := typingOptions(nil)
	opt.Output = nil
	opt.FileName = path
	require.NoError(t, NewPortrait(opt).Encode())

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, bytes.Equal(want.Bytes(), got), "old data should not remain in the file")
}

func TestPortrait_EncodeGif_InvalidOptions(t *testing.T) {
	for name, edit := range map[string]func(*Options){
		"theme":       func(o *Options) { o.Theme = "invalid" },
		"party theme": func(o *Options) { o.Theme = "party0" },
		"loop effect": func(o *Options) { o.Effect = "rightLoop0" },
		"effect":      func(o *Options) { o.Effect = "invalid" },
		"style":       func(o *Options) { o.Style = "basic-invalid" },
	} {
		t.Run(name, func(t *testing.T) {
			out := &bytes.Buffer{}
			opt := typingOptions(out)
			edit(&opt)
			assert.Error(t, NewPortrait(opt).Encode())
			assert.Zero(t, out.Len(), "nothing should be written on error")
		})
	}
}
