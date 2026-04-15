package game

import (
	"github.com/aquilax/go-perlin"
	"github.com/solarlune/resolv"
)

type levelCell struct {
	offsetX, offsetY float64

	tiles [][]uint32

	solids resolv.ShapeCollection

	creeps      []*creep
	creepShapes resolv.ShapeCollection

	space *resolv.Space

	seed int64
}

func newCell(seed int64, cellX int, cellY int) *levelCell {
	c := &levelCell{
		space: resolv.NewSpace(cellWidth, cellHeight, 16, 16),
		seed:  seed + int64(cellY)*1000000 + int64(cellX),
	}
	c.tiles = make([][]uint32, 36)
	for y := range 36 {
		c.tiles[y] = make([]uint32, 64)
	}
	return c
}

func (c *levelCell) generate() {
	const (
		alpha      = 2
		beta       = 2
		iterations = 32
	)
	p := perlin.NewPerlin(alpha, beta, iterations, c.seed)
	var max, min float64
	for y := range c.tiles {
		for x := range c.tiles[y] {
			pX, pY := float64(x), float64(y)
			pX, pY = pX/100, pY/100
			noise := p.Noise2D(pX, pY)
			if noise > max {
				max = noise
			}
			if noise < min {
				min = noise
			}
			if noise < -0.3 {
				c.tiles[y][x] = 42
			} else if noise > 0.25 {
				c.tiles[y][x] = 12
			}
		}
	}

	// Remove edge tiles to allow player to transition between cells smoothly.
	for x := range 64 {
		c.tiles[0][x] = 0
		c.tiles[35][x] = 0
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
					tags := s.Tags()
					tags.Set(tagGround)
					c.solids = append(c.solids, s)

					if y == 0 {
						continue
					}
					creep := newCreep(creepStatic)
					creep.obj.SetPosition(float64(x*16)+8, float64((y-1)*16)+8)
					c.space.Add(creep.obj)

					c.creeps = append(c.creeps, creep)
				}
			}
		}
	}
	c.space.Add(c.solids...)
}
