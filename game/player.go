package game

import "github.com/solarlune/resolv"

type Player struct {
	VelX, VelY float64 // Velocity.
	LastVelY   float64
	MinVelY    float64
	Grounded   int
	Object     *resolv.ConvexPolygon
}

func NewPlayer() *Player {
	p := &Player{
		Object: resolv.NewRectangle(0, 0, 16, 16),
	}
	return p
}
