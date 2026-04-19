package game

import (
	"math"

	"github.com/solarlune/resolv"
)

type creepType int

const (
	creepStatic        creepType = 0
	creepDynamicGround creepType = 1
	creepDynamicAir    creepType = 2
)

type creep struct {
	t             creepType
	tileID        uint32
	obj           *resolv.ConvexPolygon
	velY          float64
	flyDirection  bool
	startPosition float64
	maxDistance   float64
	dead          bool
}

func newCreep(t creepType, cell *levelCell) *creep {
	tileID := uint32(13)
	if t == creepDynamicAir {
		tileID = 28
	}

	obj := resolv.NewRectangle(0, 0, 16, 16)
	tags := obj.Tags()
	tags.Set(tagCreep)
	c := &creep{
		t:      t,
		tileID: tileID,
		obj:    obj,
	}
	c.obj.SetData(c)

	cell.space.Add(c.obj)
	cell.creeps = append(cell.creeps, c)
	cell.creepShapes = append(cell.creepShapes, c.obj)
	return c
}

func (c *creep) hit(speed float64, lastVelY float64) int {
	c.dead = true
	c.velY = -math.Max(1, math.Max(lastVelY*0.8, math.Abs(speed*0.8)))
	baseScore := float64(15)
	if c.t == creepDynamicAir {
		baseScore = 40
	}
	return int(baseScore * math.Abs(c.velY))
}
