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
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/solarlune/resolv"
)

//go:embed asset/image
var imageFS embed.FS

const (
	screenW = 512
	screenH = 288

	cellWidth  = screenW * 2
	cellHeight = screenH * 2

	lavaY = 18 * 16
)

var (
	bgColor     = color.RGBA{0, 0, 0, 255}
	playerColor = color.RGBA{0, 0, 255, 255}
	lavaColor   = color.RGBA{255, 0, 0, 255}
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

	cells map[int]*cell

	gameOver bool
}

func NewGame() *Game {
	ebiten.SetScreenFilterEnabled(false)

	g := &Game{
		l:         LoadLevel("01"),
		p:         NewPlayer(),
		playerImg: ebiten.NewImage(16, 16),
		cells:     make(map[int]*cell),
	}

	c := newCell()
	c.tiles = g.l.tiles
	c.solids = g.l.solids
	c.space.Add(c.solids...)
	c.space.Add(g.p.Object)

	g.cells[0] = c

	g.p.Object.SetPosition(32*16, 16*8.5)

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
	if g.gameOver {
		return nil
	}

	const gravity = 0.05
	nearbyShapes := g.p.Object.SelectTouchingCells(1).FilterShapes()

	const maxVelY = 5

	// Handle player input.
	if inpututil.IsKeyJustPressed(ebiten.KeyW) || inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		const bounceThreshold = 16
		const maxBounce = 1
		for i := 0; i < 2; i++ {
			startPos := g.p.Object.Position().Add(resolv.NewVector(0, 16))
			if i == 0 {
				startPos = startPos.Add(resolv.NewVector(-8, 0))
			} else {
				startPos = startPos.Add(resolv.NewVector(8, 0))
			}
			resolv.LineTest(resolv.LineTestSettings{
				Start:       startPos,
				End:         startPos.Add(resolv.NewVector(0, 32)),
				TestAgainst: nearbyShapes,
				OnIntersect: func(set resolv.IntersectionSet, index, max int) bool {
					if set.MTV.Y >= bounceThreshold {
						return false
					}
					distance := set.MTV.Y
					if distance < 7 {
						distance = 0
					} else {
						distance -= 7
					}
					pct := 1 - (distance / bounceThreshold)
					if pct > 0.5 {
						pct = 1 // Allow inexact hits to still achieve full bounce.
					}

					if g.p.Grounded != 0 {
						g.p.VelY = -g.p.LastVelY
						g.p.VelY += -maxBounce * pct
					} else if g.p.VelY <= gravity {
						g.p.VelY *= -1
						g.p.VelY += -maxBounce * pct
					} else {
						g.p.VelY = -maxBounce * pct
					}

					g.p.Object.Move(0, g.p.VelY)
					return false
				},
			})
		}
	}

	// TODO Prototyping.
	if ebiten.IsKeyPressed(ebiten.KeySpace) && ebiten.IsKeyPressed(ebiten.KeyShift) {
		g.p.VelY -= 0.25
	}

	if g.p.VelY < -maxVelY {
		g.p.VelY = -maxVelY
	}

	if g.p.Grounded != 0 {
		g.p.Grounded--
		if g.p.Grounded == 0 {
			g.p.LastVelY = 0
		}
	}

	g.p.VelY += gravity
	if g.p.VelY > maxVelY {
		g.p.VelY = maxVelY
	}

	if g.p.VelX != 0 {
		if g.p.Grounded != 0 {
			g.p.VelX *= 0.9
		} else {
			g.p.VelX *= 0.98
		}
	}

	// Prototyping.
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.p.VelX -= 0.1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.p.VelX += 0.1
	}

	checkVec := resolv.NewVector(0, g.p.VelY)
	g.p.Object.ShapeLineTest(resolv.ShapeLineTestSettings{
		Vector:      checkVec,
		TestAgainst: nearbyShapes,
		OnIntersect: func(set resolv.IntersectionSet, index, max int) bool {
			if g.p.VelY >= 0 && set.Intersections[0].Normal.Y < 0 { // Hit ground.
				if g.p.Grounded == 0 {
					g.p.LastVelY = g.p.VelY
					g.p.Grounded = 15 // 1/4 second.
				}
				g.p.VelY = 0
				g.p.Object.MoveVec(set.MTV)
				return false
			}
			return true
		},
	})

	g.p.Object.Move(g.p.VelX, g.p.VelY)

	if g.p.Object.Position().Y >= lavaY {
		g.gameOver = true
	}

	const camTargetRate = 0.4
	x := g.p.Object.Position().X
	if g.camX != x {
		delta := x - g.camX
		g.camX += delta * camTargetRate
	}
	y := g.p.Object.Position().Y
	if g.camY != y {
		delta := y - g.camY
		g.camY += delta * camTargetRate
	}

	// TODO based on cam pos, update target cell and neighbor cells (in 8 cardinal directions)
	// when updating, and no cell is found, generate and fill
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.gameOver {
		screen.Fill(lavaColor)
		return
	}

	camOffsetX := -g.camX + screenW/2
	camOffsetY := -g.camY + screenH/2
	newOp := func() *ebiten.DrawImageOptions {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(camOffsetX, camOffsetY)
		return op
	}

	// Draw background.
	bgOp := &ebiten.DrawImageOptions{}
	bgOp.GeoM.Scale(2, 2)
	screen.DrawImage(g.backgroundImages[0], bgOp)
	screen.DrawImage(g.backgroundImages[1], bgOp)
	screen.DrawImage(g.backgroundImages[2], bgOp)

	for _, cell := range g.cells {
		// TODO cull hidden cells
		for y := range cell.tiles {
			for x, tileID := range cell.tiles[y] {
				if tileID == 0 {
					continue
				}
				op := newOp()
				op.GeoM.Translate(float64(x*16), float64(y*16))
				screen.DrawImage(g.tileImages[tileID], op)
			}
		}
	}

	// Draw player placeholder sprite.
	playerOp := newOp()
	playerOp.GeoM.Translate(g.p.Object.Position().X-8, g.p.Object.Position().Y-8)
	screen.DrawImage(g.playerImg, playerOp)

	// Draw lava.
	startY := int(lavaY - g.camY + screenH/2)
	if startY < screenH {
		lavaRect := image.Rect(0, startY, screenW, screenH)
		screen.SubImage(lavaRect).(*ebiten.Image).Fill(lavaColor)
	}

	// TODO debug flag
	for _, cell := range g.cells {
		cell.space.ForEachShape(func(shape resolv.IShape, index, maxCount int) bool {
			c := color.White
			switch o := shape.(type) {
			case *resolv.Circle:
				vector.StrokeCircle(screen, float32(camOffsetX+o.Position().X), float32(camOffsetY+o.Position().Y), float32(o.Radius()), 2, c, false)
			case *resolv.ConvexPolygon:
				for _, l := range o.Lines() {
					vector.StrokeLine(screen, float32(camOffsetX+l.Start.X), float32(camOffsetY+l.Start.Y), float32(camOffsetX+l.End.X), float32(camOffsetY+l.End.Y), 2, c, false)
				}
			}
			return true
		})
	}

	ebitenutil.DebugPrint(screen, fmt.Sprintf("X  %.1f\nY  %.1f\nVX %.1f\nVY %.1f", g.p.Object.Position().X, g.p.Object.Position().Y, g.p.VelX, g.p.VelY))
}

func rectOverlaps(r1 image.Rectangle, r2 image.Rectangle) bool {
	return !r1.Empty() && !r2.Empty() &&
		r2.Min.X <= r1.Max.X && r1.Min.X <= r2.Max.X &&
		r2.Min.Y <= r1.Max.Y && r1.Min.Y <= r2.Max.Y
}
