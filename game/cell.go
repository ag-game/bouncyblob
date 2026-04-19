package game

import (
	"slices"

	"github.com/aquilax/go-perlin"
	"github.com/solarlune/resolv"
)

type levelCell struct {
	offsetX, offsetY float64

	tiles [][]uint32

	paintTiles [][][2]uint32

	solids resolv.ShapeCollection

	creeps      []*creep
	creepShapes resolv.ShapeCollection

	space *resolv.Space

	seed int64
}

func newCell(seed int64, cellX int, cellY int) *levelCell {
	maxTileID := slices.Max(allTileIDs)
	c := &levelCell{
		paintTiles: make([][][2]uint32, maxTileID+1),
		space:      resolv.NewSpace(cellW, cellH, 16, 16),
		seed:       seed + int64(cellY)*1000000 + int64(cellX),
	}
	c.tiles = make([][]uint32, cellH/16)
	for y := range cellH / 16 {
		c.tiles[y] = make([]uint32, cellW/16)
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
			pX, pY := float64(x)/(cellW/16), float64(y)/(cellH/16)
			noise := p.Noise2D(2*pX-1, 2*pY-1)
			if noise > max {
				max = noise
			}
			if noise < min {
				min = noise
			}
			if noise < -0.3 {
				c.tiles[y][x] = 8
			} else if noise > 0.25 {
				c.tiles[y][x] = 68
			}
		}
	}

	// Remove edge tiles to allow player to transition between cells smoothly.
	for x := range cellW / 16 {
		c.tiles[0][x] = 0
		c.tiles[35][x] = 0
	}

	for y := range c.tiles {
		for x, tileID := range c.tiles[y] {
			haveTileAbove := y > 0 && c.tiles[y-1][x] != 0

			// Replace ground tiles.
			if tileID == 8 {
				if haveTileAbove {
					tileID = 39
				} else {
					tileID = 10
				}
				c.tiles[y][x] = tileID
			} else if tileID == 68 {
				if haveTileAbove {
					tileID = 99
				} else {
					tileID = 70
				}
				c.tiles[y][x] = tileID
			}

			if tileID != 0 {
				c.paintTiles[tileID] = append(c.paintTiles[tileID], [2]uint32{uint32(x), uint32(y)})
			}

			// Add collision rects.
			if tileID != 0 && !haveTileAbove {
				switch tileID {
				case 13, 27, 28, 39, 57, 99:
				default:
					s := resolv.NewRectangleFromTopLeft(float64(x*16), float64(y*16), 16, 16)
					tags := s.Tags()
					tags.Set(tagGround)
					c.solids = append(c.solids, s)

					if y == 0 {
						continue
					}
					// Add static (ground) creep.
					if (x+y)%3 == 0 || (x+y)%5 == 0 || (x+y)%7 == 0 {
						creep := newCreep(creepStatic, c)
						creep.obj.SetPosition(float64(x*16)+8, float64((y-1)*16)+8)
					}

					// Add air creep.
					if y > 10 && ((x+y)%3 == 0 || (x+y)%5 == 0 || (x+y)%7 == 0) {
						haveTile := c.tiles[y-10][x] != 0
						if !haveTile {
							creep := newCreep(creepDynamicAir, c)
							if y%2 == 0 {
								creep.flyDirection = true
							}
							if y%5 == 0 {
								creep.flyDirection = !creep.flyDirection
							}
							if x%2 == 0 {
								creep.flyDirection = !creep.flyDirection
							}
							creep.obj.SetPosition(float64(x*16)+8, float64((y-10)*16)+8)
							creep.startPosition = float64(x*16 + 8)
							creep.maxDistance = float64(y * 16)
							if creep.maxDistance < 5 {
								creep.maxDistance = 5
							}
						}
					}
				}
			}
		}
	}
	c.space.Add(c.solids...)
}
