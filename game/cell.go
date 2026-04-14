package game

import (
	"github.com/solarlune/resolv"
)

type cell struct {
	offsetX, offsetY float64

	tiles [][]uint32

	solids resolv.ShapeCollection

	space *resolv.Space
}

func newCell(cellX int, cellY int) *cell {
	c := &cell{
		space: resolv.NewSpace(cellWidth, cellHeight, 16, 16),
	}
	c.tiles = make([][]uint32, 36)
	for y := range 36 {
		c.tiles[y] = make([]uint32, 64)
	}
	return c
}

func (c *cell) generate() {
	for x := range 64 {
		c.tiles[35][x] = 42
	}
	for y := range c.tiles {
		for x, tileID := range c.tiles[y] {
			c.tiles[y][x] = tileID

			// Add collision rects.
			if tileID != 0 {
				switch tileID {
				case 13, 27, 28, 57, 99:
				default:
					s := resolv.NewRectangleFromTopLeft(float64(x*16), float64(y*16), 16, 16)
					c.solids = append(c.solids, s)
				}
			}
		}
	}
	c.space.Add(c.solids...)
}
