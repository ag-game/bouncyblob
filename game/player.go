package game

import "github.com/solarlune/resolv"

type Player struct {
	VelX, VelY float64 // Velocity.
	LastVelY   float64
	Grounded   int
	Object     *resolv.ConvexPolygon
	space      *resolv.Space
}

func NewPlayer(space *resolv.Space) *Player {
	p := &Player{
		Object: resolv.NewRectangle(0, 0, 16, 16),
		space:  space,
	}
	space.Add(p.Object) // TODO need tags?
	return p
}
