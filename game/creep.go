package game

import "github.com/solarlune/resolv"

type creepType int

const (
	creepStatic        creepType = 0
	creepDynamicGround creepType = 1
	creepDynamicAir    creepType = 2
)

type creep struct {
	t   creepType
	obj *resolv.ConvexPolygon
}

func newCreep(t creepType) *creep {
	obj := resolv.NewRectangle(0, 0, 16, 16)
	tags := obj.Tags()
	tags.Set(tagCreep)
	return &creep{
		t:   t,
		obj: obj,
	}
}
