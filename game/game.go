package game

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

//go:embed asset/image
var imageFS embed.FS

const (
	screenW = 512
	screenH = 288
)

var (
	bgColor     = color.RGBA{0, 0, 0, 255}
	playerColor = color.RGBA{0, 0, 255, 255}
)

func loadImage(fileName string) *ebiten.Image {
	f, err := imageFS.Open(filepath.ToSlash(filepath.Join("asset", "image", fileName)))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// Decode image data.
	source, _, err := image.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(source)
}

type Game struct {
	camX, camY float64 // Camera position.

	p *Player

	l                *level
	tileImages       []*ebiten.Image
	backgroundImages []*ebiten.Image

	playerImg *ebiten.Image
}

func NewGame() *Game {
	ebiten.SetScreenFilterEnabled(false)

	g := &Game{
		l:         LoadLevel("01"),
		p:         NewPlayer(),
		playerImg: ebiten.NewImage(16, 16),
	}
	g.p.Y = screenH - 32 // TODO Add Player spawn entity in Tiled.

	g.playerImg.Fill(playerColor)

	backgrounds := []string{
		"desert_0",
		"desert_1",
		"desert_2",
	}
	for _, bgName := range backgrounds {
		img := loadImage("desert/background/" + bgName + ".png")
		g.backgroundImages = append(g.backgroundImages, img)
	}

	tileImage := loadImage("desert/tile/tiles.png")

	t := g.l.m.Tilesets[0]
	g.tileImages = make([]*ebiten.Image, t.TileCount)

	var y int
	for i := 0; i < t.TileCount; i++ {
		x := i % t.Columns
		if x == 0 && i != 0 {
			y++
		}
		r := image.Rect(x*16, y*16, (x+1)*16, (y+1)*16)
		g.tileImages[i] = tileImage.SubImage(r).(*ebiten.Image)
	}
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

	// Prototyping.
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.p.VelX -= 0.1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.p.VelX += 0.1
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
	maxY := float64(1000) // TODO Calculate based on level size?
	if g.p.Y < maxY {
		g.p.VelY += 0.1
	} else if g.p.Y > maxY {
		// TODO handle out of bounds
	}

	const camTargetRate = 0.9
	if g.camX != g.p.X {
		delta := g.p.X - g.camX
		g.camX += delta * camTargetRate
	}
	if g.camY != g.p.Y {
		delta := g.p.Y - g.camY
		g.camY += delta * camTargetRate
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	newOp := func() *ebiten.DrawImageOptions {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-g.camX+screenW/2, -g.camY+screenH/2)
		return op
	}

	// Draw background.
	bgOp := newOp()
	bgOp.GeoM.Translate(0, -20)
	bgOp.GeoM.Scale(2, 2)
	screen.DrawImage(g.backgroundImages[0], bgOp)
	screen.DrawImage(g.backgroundImages[1], bgOp)
	screen.DrawImage(g.backgroundImages[2], bgOp)

	for y := range g.l.tiles {
		for x, tileID := range g.l.tiles[y] {
			if tileID == 0 {
				continue
			}
			op := newOp()
			op.GeoM.Translate(float64(x*16), float64(y*16))
			screen.DrawImage(g.tileImages[tileID], op)
		}
	}

	// Draw player placeholder sprite.
	playerOp := newOp()
	playerOp.GeoM.Translate(g.p.X, g.p.Y)
	screen.DrawImage(g.playerImg, playerOp)

	// TODO debug flag
	ebitenutil.DebugPrint(screen, fmt.Sprintf("X  %.1f\nY  %.1f\nVX %.1f\nVY %.1f", g.p.X, g.p.Y, g.p.VelX, g.p.VelY))
}
