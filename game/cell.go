package game

import "github.com/solarlune/resolv"

type cell struct {
	tiles [][]uint32

	solids resolv.ShapeCollection

	space *resolv.Space
}

func newCell() *cell {
	c := &cell{
		space: resolv.NewSpace(cellWidth, cellHeight, 16, 16),
	}
	c.tiles = make([][]uint32, 36)
	for y := range 36 {
		c.tiles[y] = make([]uint32, 64)
	}
	for x := range 8 {
		c.tiles[0][x] = 46
	}
	return c
}
