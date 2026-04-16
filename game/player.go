package game

import "github.com/solarlune/resolv"

type Player struct {
	VelX, VelY float64 // Velocity.
	LastVelY   float64
	MinVelY    float64
	Direction  bool
	Grounded   int
	Idle       int
	Object     *resolv.ConvexPolygon
	Pink       bool
}

func NewPlayer() *Player {
	p := &Player{
		Object: resolv.NewRectangle(0, 0, 16, 16),
		Idle:   2,
	}
	return p
}
