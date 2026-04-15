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
	t    creepType
	obj  *resolv.ConvexPolygon
	velY float64
	dead bool
}

func newCreep(t creepType) *creep {
	obj := resolv.NewRectangle(0, 0, 16, 16)
	tags := obj.Tags()
	tags.Set(tagCreep)
	c := &creep{
		t:   t,
		obj: obj,
	}
	c.obj.SetData(c)
	return c
}

func (c *creep) hit(speed float64, lastVelY float64) {
	c.dead = true
	c.velY = -math.Max(1, math.Max(lastVelY*0.8, math.Abs(speed*0.8)))
}
