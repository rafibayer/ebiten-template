package game

import (
	"fmt"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	Settings *Settings

	ui        debugui.DebugUI
	uiCapture bool

	frameCount, tickCount int

	paused bool
	debug  bool

	camX, camY float64
	zoom       float64

	world      *ebiten.Image
	worldPxBuf []byte // pixel buffer: width * height * 4 (R,G,B,A)
}

func NewGame(settings *Settings) *Game {
	if settings == nil {
		settings = &DefaultSettings
	}

	return &Game{
		Settings: settings,

		frameCount: 0,
		tickCount:  0,

		camX: 100,
		camY: 150,
		zoom: 0.5,

		world:      ebiten.NewImage(settings.GameWidth, settings.GameHeight),
		worldPxBuf: make([]byte, settings.GameWidth*settings.GameHeight*4), // pheromone buffer: 4 bytes per pixel (R,G,B,A)

	}
}

func (g *Game) Update() error {
	capture, err := g.ui.Update(ui(g))
	if err != nil {
		return fmt.Errorf("error updating ui: %w", err)
	}
	g.uiCapture = capture > 0
	g.handleCamera()

	// return early if paused, anything before this should still happen
	if g.paused {
		return nil
	}

	g.tickCount++
	return nil
}
