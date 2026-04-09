package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenW = 416
	screenH = 234
)

var (
	bgColor     = color.RGBA{0, 0, 0, 255}
	playerColor = color.RGBA{0, 0, 255, 255}
)

type Game struct {
	p *Player
}

func NewGame() *Game {
	g := &Game{
		p: NewPlayer(),
	}
	g.p.Y = screenH - 32 // TODO Add Player spawn entity in Tiled.
	return g
}

func (g *Game) Layout(outsideWidth int, outsideHeight int) (screenWidth int, screenHeight int) {
	return screenW, screenH
}

func (g *Game) Update() error {
	// Handle player input.
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		g.p.VelY = -0.5
	}

	if g.p.VelX != 0 || g.p.VelY != 0 {
		// Apply player velocity.
		g.p.X, g.p.Y = g.p.X+g.p.VelX, g.p.Y+g.p.VelY

		// Apply deceleration.
		g.p.VelX *= 0.9
		g.p.VelY *= 0.9
		const sigma = 0.01
		if g.p.VelX > -sigma && g.p.VelX < sigma {
			g.p.VelX = 0
		}
		if g.p.VelY > -sigma && g.p.VelY < sigma {
			g.p.VelY = 0
		}
	}

	// Apply gravity.
	groundY := float64(screenH - 16) // TODO Prototyping only.
	if g.p.Y < groundY {
		g.p.VelY += 0.1
	} else if g.p.Y > groundY {
		g.p.Y = groundY
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw background.
	screen.Fill(bgColor)

	// Draw player placeholder sprite.
	const playerSize = 16
	r := image.Rect(0, 0, playerSize, playerSize)
	r = r.Add(image.Point{int(g.p.X), int(g.p.Y)})
	screen.SubImage(r).(*ebiten.Image).Fill(playerColor)
}
