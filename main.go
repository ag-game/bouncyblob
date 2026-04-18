package main

import (
	"flag"
	"log"

	"codeberg.org/tslocum/game2026/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	var (
		seed     int64
		mute     bool
		windowed bool
		zoomOut  bool
		debug    int
	)
	flag.Int64Var(&seed, "seed", 0, "seed")
	flag.BoolVar(&mute, "mute", false, "start muted")
	flag.BoolVar(&windowed, "windowed", false, "start windowed")
	flag.BoolVar(&zoomOut, "zoom", false, "start zoomed out")
	flag.IntVar(&debug, "debug", 0, "debug level")
	flag.Parse()

	g := game.NewGame()
	g.SetSeed(seed)
	g.SetMute(mute)
	g.SetFullscreen(!windowed)
	g.SetZoomOut(zoomOut)
	g.SetDebug(debug)

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}
