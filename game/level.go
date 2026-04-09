package game

import (
	"embed"
	"log"

	"github.com/lafriks/go-tiled"
)

//go:embed asset/tileset asset/map
var embedLevel embed.FS

type level struct {
	tiles [][]uint32
	m     *tiled.Map
}

func LoadLevel(levelName string) *level {
	m, err := tiled.LoadFile("asset/map/"+levelName+".tmx", tiled.WithFileSystem(embedLevel))
	if err != nil {
		log.Fatalf("failed to load map %s: %s", levelName, err)
	}

	level := &level{
		m: m,
	}
	level.tiles = make([][]uint32, m.Height)
	for y := range level.tiles {
		level.tiles[y] = make([]uint32, m.Width)
	}

	for _, l := range m.Layers {
		var x int
		var y int
		for _, t := range l.Tiles {
			level.tiles[y][x] = t.ID

			x++
			if x == m.Width {
				y++
				x = 0
			}
		}
	}

	return level
}
