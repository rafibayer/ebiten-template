package game

import "image/color"

var (
	WHITE = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	BLACK = color.RGBA{A: 255}
)

func Fade(c color.RGBA, factor float32) color.RGBA {
	return color.RGBA{
		R: uint8(float32(c.R) * factor),
		G: uint8(float32(c.G) * factor),
		B: uint8(float32(c.B) * factor),
		A: c.A,
	}
}
