package game

import (
	"math/rand"

	"github.com/aquilax/go-perlin"
	"github.com/solarlune/resolv"
)

type cell struct {
	offsetX, offsetY float64

	tiles [][]uint32

	solids resolv.ShapeCollection

	space *resolv.Space

	rand rand.Source
}

func newCell(cellX int, cellY int) *cell {
	c := &cell{
		space: resolv.NewSpace(cellWidth, cellHeight, 16, 16),
		rand:  rand.NewSource(1), // TODO seed
	}
	c.tiles = make([][]uint32, 36)
	for y := range 36 {
		c.tiles[y] = make([]uint32, 64)
	}
	return c
}

func (c *cell) generate() {
	const (
		alpha      = 2
		beta       = 2
		iterations = 32
	)
	seed := int64(1)
	p := perlin.NewPerlin(alpha, beta, iterations, seed)
	var max, min float64
	for y := range c.tiles {
		for x := range c.tiles[y] {
			pX, pY := float64(x)/(cellWidth/16), float64(y)/(cellHeight/16)
			noise := p.Noise2D(pX, pY)
			if noise > max {
				max = noise
			}
			if noise < min {
				min = noise
			}
			if noise < -0.3 {
				c.tiles[y][x] = 42
			} else if noise > 0.2 {
				c.tiles[y][x] = 12
			}
		}
	}

	for y := range c.tiles {
		for x, tileID := range c.tiles[y] {
			// Add collision rects.
			haveTileAbove := y > 0 && c.tiles[y-1][x] != 0
			if tileID != 0 && !haveTileAbove {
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
