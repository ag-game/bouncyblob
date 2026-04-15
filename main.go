package main

import (
	"flag"
	"log"

	"codeberg.org/tslocum/game2026/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	var (
		seed       int64
		fullscreen bool
		debug      int
	)
	flag.Int64Var(&seed, "seed", 0, "seed")
	flag.BoolVar(&fullscreen, "fullscreen", false, "start fullscreen")
	flag.IntVar(&debug, "debug", 0, "debug level")
	flag.Parse()

	g := game.NewGame()
	g.SetSeed(seed)
	g.SetFullscreen(fullscreen)
	g.SetDebug(debug)

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}
