package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/rafibayer/ebiten-template/game"
)

func main() {
	game := game.NewGame(nil)
	ebiten.SetTPS(game.Settings.TPS)
	ebiten.SetWindowSize(game.Settings.ScreenWidth, game.Settings.ScreenHeight)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
