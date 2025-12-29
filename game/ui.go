package game

import (
	"image"

	"github.com/ebitengine/debugui"
)

func ui(g *Game) func(ctx *debugui.Context) error {
	return func(ctx *debugui.Context) error {
		const x0 = 50
		const y0 = 50
		const width = 250
		const height = 200
		const x1 = x0 + width
		const y1 = y0 + height

		// Window(title, default position/size, contents)
		ctx.Window("ui", image.Rect(x0, y0, x1, y1), func(layout debugui.ContainerLayout) {
			ctx.Checkbox(&g.paused, "pause")
			ctx.Checkbox(&g.debug, "debug")
		})
		return nil
	}
}
