package main

import (
	"log"

	"codeberg.org/tslocum/game2026/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	g := game.NewGame()

	err := ebiten.RunGame(g)
	if err != nil {
		log.Fatal(err)
	}
}
