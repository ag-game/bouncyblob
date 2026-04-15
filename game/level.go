package game

import (
	"embed"
	"log"

	"github.com/lafriks/go-tiled"
	"github.com/solarlune/resolv"
)

//go:embed asset/tileset asset/map
var embedLevel embed.FS

type level struct {
	tiles [][]uint32
	m     *tiled.Map

	solids resolv.ShapeCollection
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

			// Add collision rects.
			if t.ID != 0 {
				switch t.ID {
				case 13, 27, 28, 57, 99:
				default:
					s := resolv.NewRectangleFromTopLeft(float64(x*16), float64(y*16), 16, 16)
					s.Tags().Set(tagGround)
					level.solids = append(level.solids, s)
				}
			}

			x++
			if x == m.Width {
				y++
				x = 0
			}
		}
	}

	return level
}
