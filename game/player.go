package game

type Player struct {
	X, Y       float64 // Position.
	VelX, VelY float64 // Velocity.
}

func NewPlayer() *Player {
	return &Player{}
}
