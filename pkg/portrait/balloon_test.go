package portrait

import (
	"image"
	"image/color"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateBalloonGrid(t *testing.T) {
	border := 1
	innerW := 20
	innerH := 10
	grid := generateBalloonGrid(innerW, innerH, border)

	bodyW := innerW + border*2
	bodyH := innerH + border*2
	tailW := border * len(balloonTailPattern[0])
	tailH := border * len(balloonTailPattern)
	totalW := tailW + bodyW

	assert.Equal(t, bodyH, len(grid), "grid height should equal bodyH")
	for _, row := range grid {
		assert.Equal(t, totalW, len(row), "each grid row width should match tailW+bodyW")
	}

	// Body corners (body-local coords) should be transparent
	cornerCut := border * balloonCornerSteps
	bodyX := tailW
	assert.Equal(t, 0, grid[0][bodyX], "body top-left corner should be transparent")
	assert.Equal(t, 0, grid[0][bodyX+bodyW-1], "body top-right corner should be transparent")
	assert.Equal(t, 0, grid[bodyH-1][bodyX], "body bottom-left corner should be transparent")
	assert.Equal(t, 0, grid[bodyH-1][bodyX+bodyW-1], "body bottom-right corner should be transparent")

	// Inside corner cut area should be transparent
	if cornerCut > 1 {
		assert.Equal(t, 0, grid[0][bodyX+1], "body top-left inner corner should be transparent")
	}

	// Body border cells (non-corner) should be 1
	assert.Equal(t, 1, grid[0][bodyX+cornerCut], "body top border should be 1")
	assert.Equal(t, 1, grid[cornerCut][bodyX+bodyW-1], "body right border should be 1")

	// Inner body cells should be fill (2)
	assert.Equal(t, 2, grid[cornerCut][bodyX+cornerCut], "inner body cell should be fill (2)")

	// Tail cells should be present (1 or 2) in tail area
	tailY := (bodyH - tailH) / 2
	tailFound := false
	for y := tailY; y < tailY+tailH; y++ {
		for x := 0; x < tailW; x++ {
			if grid[y][x] != 0 {
				tailFound = true
			}
		}
	}
	assert.True(t, tailFound, "tail cells should be present")

	// Outside tail area should be transparent
	assert.Equal(t, 0, grid[0][0], "above tail area should be transparent")
}

func TestGenerateBalloonGrid_Border2(t *testing.T) {
	border := 2
	innerW := 40
	innerH := 20
	grid := generateBalloonGrid(innerW, innerH, border)

	bodyW := innerW + border*2
	bodyH := innerH + border*2
	tailW := border * len(balloonTailPattern[0])
	totalW := tailW + bodyW

	assert.Equal(t, bodyH, len(grid), "grid height should equal bodyH")
	for _, row := range grid {
		assert.Equal(t, totalW, len(row), "each grid row width should match tailW+bodyW")
	}

	// Body corners should be transparent
	cornerCut := border * balloonCornerSteps
	bodyX := tailW
	assert.Equal(t, 0, grid[0][bodyX], "body top-left corner should be transparent")
	assert.Equal(t, 0, grid[0][bodyX+cornerCut-1], "body top-left inner corner should be transparent")

	// Non-corner top body border should be 1
	assert.Equal(t, 1, grid[0][bodyX+cornerCut], "body top border should be 1")

	// Inner body cells should be fill (2)
	assert.Equal(t, 2, grid[cornerCut][bodyX+cornerCut], "inner body cell should be fill (2)")
}

func TestGenerateBalloonGrid_RoundedCorners(t *testing.T) {
	want := [][]int{
		{0, 0, 0, 1, 1},
		{0, 0, 1, 2, 2},
		{0, 1, 2, 2, 2},
		{1, 2, 2, 2, 2},
		{1, 2, 2, 2, 2},
	}

	for _, border := range []int{1, 2, 4} {
		p := newBalloonParams(20*border, 14*border, border)
		grid := generateBalloonGrid(20*border, 14*border, border)

		for y := 0; y < len(want)*border; y++ {
			for x := 0; x < len(want[0])*border; x++ {
				v := want[y/border][x/border]
				left, right := p.bodyX+x, p.bodyX+p.bodyW-1-x
				bottom := p.bodyH - 1 - y
				assert.Equal(t, v, grid[y][left], "top-left border=%d x=%d y=%d", border, x, y)
				assert.Equal(t, v, grid[y][right], "top-right border=%d x=%d y=%d", border, x, y)
				assert.Equal(t, v, grid[bottom][left], "bottom-left border=%d x=%d y=%d", border, x, y)
				assert.Equal(t, v, grid[bottom][right], "bottom-right border=%d x=%d y=%d", border, x, y)
			}
		}
	}
}

func TestGenerateBalloonGrid_SlantedTail(t *testing.T) {
	want := [][]int{
		{0, 0, 0, 1, 2},
		{0, 0, 1, 2, 2},
		{0, 1, 2, 2, 2},
		{0, 1, 2, 2, 2},
		{1, 2, 1, 1, 2},
		{1, 1, 0, 1, 2},
		{0, 0, 0, 1, 2},
	}

	for _, border := range []int{1, 2, 4} {
		p := newBalloonParams(20*border, 14*border, border)
		grid := generateBalloonGrid(20*border, 14*border, border)
		top := p.tailY - border

		for y := 0; y < len(want)*border; y++ {
			for x := 0; x < len(want[0])*border; x++ {
				assert.Equal(t, want[y/border][x/border], grid[top+y][x], "border=%d x=%d y=%d", border, x, y)
			}
		}
	}
}

func TestPortrait_DrawBalloon(t *testing.T) {
	// Test balloon encoding via Encode()
	opts := Options{
		Size:               32,
		BaseSize:           32,
		Multiple:           1,
		Style:              "basic",
		Theme:              "white",
		BackgroundColor:    &color.RGBA{R: 0, G: 0, B: 0, A: 255},
		Format:             "png",
		Output:             io.Discard,
		Text:               "Hello!",
		Balloon:            true,
		BalloonBorderColor: &color.RGBA{R: 0, G: 0, B: 0, A: 255},
		BalloonFillColor:   &color.RGBA{R: 255, G: 255, B: 255, A: 255},
	}
	p := NewPortrait(opts)
	err := p.Encode()
	assert.NoError(t, err, "Portrait.Encode() with balloon should not fail")
}

func TestPortrait_DrawBalloon_DefaultColors(t *testing.T) {
	// Test balloon with nil colors (use defaults)
	opts := Options{
		Size:            32,
		BaseSize:        32,
		Multiple:        1,
		Style:           "basic",
		Theme:           "white",
		BackgroundColor: &color.RGBA{R: 0, G: 0, B: 0, A: 255},
		Format:          "png",
		Output:          io.Discard,
		Text:            "Test",
		Balloon:         true,
	}
	p := NewPortrait(opts)
	err := p.Encode()
	assert.NoError(t, err, "Portrait.Encode() with balloon (nil colors) should not fail")
}

func TestPortrait_DrawBalloon_WithTextColor(t *testing.T) {
	// Test balloon with explicit text color
	opts := Options{
		Size:            64,
		BaseSize:        32,
		Multiple:        2,
		Style:           "basic",
		Theme:           "white",
		BackgroundColor: &color.RGBA{R: 26, G: 26, B: 26, A: 255},
		Format:          "png",
		Output:          io.Discard,
		Text:            "Cock-a-doodle-doo!",
		TextColor:       &color.RGBA{R: 255, G: 0, B: 0, A: 255},
		TextFontSize:    14,
		Balloon:         true,
	}
	p := NewPortrait(opts)
	err := p.Encode()
	assert.NoError(t, err, "Portrait.Encode() with balloon and explicit text color should not fail")
}

func TestPortrait_Balloon_NotUsedWithoutText(t *testing.T) {
	// Balloon flag without text should not affect output (no balloon rendered)
	opts := Options{
		Size:            32,
		BaseSize:        32,
		Multiple:        1,
		Style:           "basic",
		Theme:           "white",
		BackgroundColor: &color.RGBA{R: 0, G: 0, B: 0, A: 255},
		Format:          "png",
		Output:          io.Discard,
		Balloon:         true,
		// Text is empty
	}
	p := NewPortrait(opts)
	err := p.Encode()
	assert.NoError(t, err, "Portrait.Encode() with balloon but no text should not fail")
}

func TestGridSize_Empty(t *testing.T) {
	w, h := gridSize([][]int{})
	assert.Equal(t, 0, w)
	assert.Equal(t, 0, h)
}

func TestBalloonBorderThickness_Zero(t *testing.T) {
	assert.Equal(t, 1, balloonBorderThickness(0))
	assert.Equal(t, 1, balloonBorderThickness(-1))
}

func TestNewBalloonCanvas_BalloonTallerThanPortrait(t *testing.T) {
	portraitSize := 32
	balloonW := 50
	balloonH := 100 // taller than portraitSize
	bgColor := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	portrait := image.NewPaletted(image.Rect(0, 0, portraitSize, portraitSize), color.Palette{color.Transparent})
	canvas := newBalloonCanvas(portraitSize, balloonW, balloonH, bgColor, portrait)
	assert.Equal(t, portraitSize+balloonW, canvas.Bounds().Dx())
	assert.Equal(t, balloonH, canvas.Bounds().Dy())
}
