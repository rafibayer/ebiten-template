package game

type Settings struct {
	TPS int

	ScreenWidth, ScreenHeight int
	GameWidth, GameHeight     int
}

// Default parameters if nil is passed to NewGame.
var DefaultSettings = Settings{
	TPS: 60,

	GameWidth:  1600,
	GameHeight: 900,

	ScreenWidth:  1920,
	ScreenHeight: 1080,
}
