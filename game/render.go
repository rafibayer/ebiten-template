package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) Draw(screen *ebiten.Image) {
	drawScreenSpace(g, screen)
	drawWorldSpace(g)

	screen.DrawImage(g.world, g.cameraOpts())

	g.frameCount++
}

func (g *Game) cameraOpts() *ebiten.DrawImageOptions {
	// translate op for drawing world in screen space with pan and zoom
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-g.camX, -g.camY)                                                        // Pan (world space)
	op.GeoM.Translate(-float64(g.Settings.ScreenWidth)/2, -float64(g.Settings.ScreenHeight)/2) //  Move pivot to center of screen
	op.GeoM.Scale(g.zoom, g.zoom)                                                              // Zoom
	op.GeoM.Translate(float64(g.Settings.ScreenWidth)/2, float64(g.Settings.ScreenHeight)/2)   //  Move pivot back
	return op
}

func (g *Game) screenToWorldSpace(x float64, y float64) (float64, float64) {
	transform := g.cameraOpts().GeoM
	transform.Invert()
	return transform.Apply(x, y)
}

func drawScreenSpace(g *Game, screen *ebiten.Image) {
	g.ui.Draw(screen)
	if g.debug {
		s := struct {
			FPS, TPS              int
			FrameCount, TickCount int
		}{
			FPS:        int(ebiten.ActualFPS()),
			TPS:        int(ebiten.ActualTPS()),
			FrameCount: g.frameCount,
			TickCount:  g.tickCount,
		}
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%+v", s), 0, 0)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("pan (%.1f, %1.f), zoom %.1f", g.camX, g.camY, g.zoom), 0, 25)

		x, y := g.mousePosScreen()
		w := g.mousePosWorld()
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("screen (%d, %d), world (%.2f, %.2f)", x, y, w.X, w.Y), 0, 50)

	}
}

// drawCalls should be ordered from back to front.
func drawWorldSpace(g *Game) {
	// game world bounding box
	vector.StrokeRect(g.world, 0, 0, float32(g.Settings.GameWidth), float32(g.Settings.GameHeight), 5, color.White, false)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return g.Settings.ScreenWidth, g.Settings.ScreenHeight
}
