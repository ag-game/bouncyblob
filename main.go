package main

import (
	"flag"
	"log"

	"codeberg.org/tslocum/game2026/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	var debug int
	flag.IntVar(&debug, "debug", 0, "debug level")
	flag.Parse()

	g := game.NewGame()
	g.SetDebug(debug)

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}
