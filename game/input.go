package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	vec2 "github.com/rafibayer/ebiten-template/vector"
)

func (g *Game) mousePosScreen() (x, y int) {
	return ebiten.CursorPosition()
}

func (g *Game) mousePosWorld() vec2.Vector {
	x, y := g.mousePosScreen()
	xw, yw := g.screenToWorldSpace(float64(x), float64(y))
	return vec2.Vector{X: xw, Y: yw}
}

func (g *Game) handleCamera() {
	// Camera movement
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.camY -= 4
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.camY += 4
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.camX -= 4
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.camX += 4
	}

	_, wheel := ebiten.Wheel()

	// Zoom
	if ebiten.IsKeyPressed(ebiten.KeyQ) || wheel > 0 {
		g.zoom *= 1.03
	}
	if ebiten.IsKeyPressed(ebiten.KeyE) || wheel < 0 {
		g.zoom *= 0.97
	}
}
