package game

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"io"
	"io/fs"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/solarlune/resolv"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

//go:embed asset/image
var imageFS embed.FS

//go:embed asset/audio
var audioFS embed.FS

const (
	screenW = 512
	screenH = 288

	cellW = screenW * 2
	cellH = screenH * 2

	lavaY = 20 * 16

	maxVelY = cellH

	sampleRate = 44100

	maxDebug = 2
)

var (
	tagGround = resolv.NewTag("Ground")
	tagCreep  = resolv.NewTag("Creep")

	Sounds       = make(map[string][]byte)
	SoundLoaders = make(map[string]audioFunc)
	Players      = make(map[string]chan *audio.Player)

	SoundVolumes = map[string]float64{
		"die":    0.4,
		"hit0":   0.4,
		"hit1":   0.4,
		"hit2":   0.4,
		"hit3":   0.4,
		"hit4":   0.4,
		"hit5":   0.4,
		"hit6":   0.4,
		"hit7":   0.4,
		"hit8":   0.4,
		"hit9":   0.4,
		"jump":   0.6,
		"music":  1,
		"pause":  0.25,
		"score1": 0.5,
		"score2": 0.5,
		"score3": 0.5,
	}
)

var (
	bgColor          = color.RGBA{0, 0, 0, 255}
	playerColor      = color.RGBA{0, 0, 255, 255}
	lavaColor        = color.RGBA{255, 0, 0, 255}
	debugGroundColor = color.RGBA{210, 180, 140, 255}
	debugCreepColor  = color.RGBA{0, 255, 0, 255}
)

var allTileIDs = []uint32{
	8, 9, 10, 11, 12, 27, 39, 42, 57, 68, 69, 70, 71, 99,
}

// audioStream is an audio stream.
type audioStream interface {
	io.ReadSeeker
	Length() int64
}

// audioFunc is an audio loader function.
type audioFunc func([]byte) (audioStream, error)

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

// loadMP3 loads MP3 audio data.
func loadMP3(buf []byte) (audioStream, error) {
	stream, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}

	return stream, nil
}

// loadOGG loads OGG audio data.
func loadOGG(buf []byte) (audioStream, error) {
	stream, err := vorbis.DecodeWithSampleRate(sampleRate, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	return stream, nil
}

// loadWAV loads WAV audio data.
func loadWAV(buf []byte) (audioStream, error) {
	stream, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	return stream, nil
}

// newStream returns a new stream for the specified sound.
func newStream(name string) (audioStream, error) {
	loader := SoundLoaders[name]
	if loader == nil {
		return nil, fmt.Errorf("unrecognized audio format: %s", name)
	}
	buf := Sounds[name]
	if buf == nil {
		return nil, fmt.Errorf("unrecognized sound: %s", name)
	}
	return loader(buf)
}

// playSound plays the specified sound at the provided screen location, applying
// stereo panning. The base volume is multiplied by the volume parameter.
func playSound(name string, volume float64) *audio.Player {
	// Obtain a pre-loaded player from the associated Players channel.
	player := <-Players[name]

	// Calculate volume.
	v := SoundVolumes[name] * volume

	// Apply volume.
	if v != 1 {
		player.SetVolume(v)
	}

	// Start playing sound.
	player.Play()
	return player
}

type Game struct {
	camX, camY float64 // Camera position.

	camScale       float64
	camScaleTarget float64

	camOffsetX, camOffsetY float64

	p *Player

	l                *level
	tileImages       []*ebiten.Image
	backgroundImages []*ebiten.Image

	playerImg *ebiten.Image

	playerPinkFrames  []*ebiten.Image
	playerGreenFrames []*ebiten.Image

	offscreenImg *ebiten.Image

	cells map[string]*levelCell

	cellX, cellY int

	visible [9]*levelCell

	lastCell *levelCell

	seed int64

	manualSeed bool

	mute bool

	fullscreen bool

	zoomOut bool

	score        int
	scoreDisplay int

	audioContext *audio.Context

	musicPlayer *audio.Player

	initialized bool

	highestVelocity        float64
	highestVelocityAwarded bool

	statusHighestVelocity int // Ticks to show highest velocity information.

	highestHeight        float64
	highestHeightAwarded bool

	statusHighestHeight int // Ticks to show highest height information.

	highestScore        int
	highestScoreAwarded bool

	statusHighestScore int // Ticks to show highest height information.

	printer *message.Printer

	debug int

	tick int

	drawTick int

	gameOverTick int
	gameOverMsg  bool

	pause      bool
	pauseMusic bool

	retryTick int

	exitTick int

	gameOver bool

	inputMode bool
	inputText string
}

func NewGame() *Game {
	g := &Game{
		camScale:        1,
		camScaleTarget:  1,
		l:               LoadLevel("01"),
		p:               NewPlayer(),
		offscreenImg:    ebiten.NewImage(screenW, screenH),
		fullscreen:      runtime.GOARCH != "wasm",
		printer:         message.NewPrinter(language.English),
		highestVelocity: 10,
		highestHeight:   6000,
		highestScore:    100000,
	}
	return g
}

// newPlayer returns a new player for the specified sound.
func (g *Game) newPlayer(name string, loop bool) (*audio.Player, error) {
	// Create new stream.
	stream, err := newStream(name)
	if err != nil {
		return nil, err
	}

	// Loop stream when enabled. This is used when playing music.
	var s io.ReadSeeker
	if loop {
		s = audio.NewInfiniteLoop(stream, stream.Length())
	} else {
		s = stream
	}

	// Create new player.
	player, err := g.audioContext.NewPlayer(s)
	if err != nil {
		return nil, err
	}

	// Set buffer size. Non-looping sounds use a small buffer for instant playback.
	// Looping sounds use a large buffer for better performance.
	if !loop {
		player.SetBufferSize(50 * time.Millisecond)
	} else {
		player.SetBufferSize(500 * time.Millisecond)
	}
	return player, nil
}

// generatePlayers generates ready-to-use players for the specified sound.
func (g *Game) generatePlayers(name string, loop bool, players chan *audio.Player) {
	for {
		player, err := g.newPlayer(name, loop)
		if err != nil {
			log.Fatal(err)
		}
		players <- player
	}
}

// loadAudio loads all audio assets by associating the appropriate loader
// functions with each audio file and starting goroutines to generate sound
// players on-demand.
func (g *Game) loadAudio() {
	g.audioContext = audio.NewContext(sampleRate)

	// Associate loader functions with audio assets.
	extensions := []string{".mp3", ".ogg", ".wav"}
	songNames := []string{"music"}
	err := fs.WalkDir(audioFS, filepath.ToSlash(filepath.Join("asset", "audio")), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		} else if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(d.Name())
		if !slices.Contains(extensions, ext) {
			return nil
		}
		name := strings.TrimSuffix(filepath.Base(d.Name()), ext)
		buf, err := audioFS.ReadFile(path)
		if err != nil {
			return err
		}
		Sounds[name] = buf
		switch ext {
		case ".mp3":
			SoundLoaders[name] = loadMP3
		case ".ogg":
			SoundLoaders[name] = loadOGG
		case ".wav":
			SoundLoaders[name] = loadWAV
		default:
			return fmt.Errorf("unrecognized audio extension: %s", ext)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// Create a channel for each audio asset holding two ready-to-use players.
	Players = make(map[string]chan *audio.Player)
	for name := range Sounds {
		Players[name] = make(chan *audio.Player, 2)
		go g.generatePlayers(name, slices.Contains(songNames, name), Players[name])
	}

	g.musicPlayer = playSound("music", 1)
	if g.mute {
		g.musicPlayer.Pause()
	}
}

func (g *Game) initialize() {
	if !g.gameOver {
		ebiten.SetWindowTitle("Bouncy Blob")
		ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
		ebiten.SetScreenClearedEveryFrame(false)
		ebiten.SetScreenFilterEnabled(false)

		if g.fullscreen {
			ebiten.SetFullscreen(true)
		}

		g.loadAudio()

		if g.zoomOut {
			g.camScale = 0.25
			g.camScaleTarget = 0.25
		}
	} else {
		if !g.manualSeed {
			g.seed = 0
		}
		g.score = 0
		g.scoreDisplay = 0
		g.cellX, g.cellY = 0, 0
		g.p.VelX, g.p.VelY = 0, 0
		g.p.MinVelY = 0
		g.p.LastVelY = 0
		g.p.Grounded = 0
		g.tick = 0
		g.retryTick = 0
		g.gameOverTick = 0
		g.gameOverMsg = false
		g.inputMode = false
		g.highestVelocityAwarded = false
		g.highestHeightAwarded = false
		g.highestScoreAwarded = false
	}

	g.cells = make(map[string]*levelCell)

	if g.seed == 0 {
		g.seed = time.Now().Unix()
	}
	log.Printf("Seed %d", g.seed)

	c := newCell(g.seed, 0, 0)
	c.tiles = g.l.tiles
	c.solids = g.l.solids
	c.space.Add(c.solids...)
	c.space.Add(g.p.Object)

	for y := range c.tiles {
		for x, tileID := range c.tiles[y] {
			if tileID == 0 {
				continue
			}
			c.paintTiles[tileID] = append(c.paintTiles[tileID], [2]uint32{uint32(x), uint32(y)})
		}
	}

	creep := newCreep(creepStatic, c)
	creep.obj.SetPosition(38*16+8, 3*16+8)

	g.cells["0,0"] = c

	startX, startY := float64(32*16), float64(16*9.55)
	g.p.Object.SetPosition(startX, startY)
	g.camX, g.camY = startX, startY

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

	playerImage := loadImage("blockland/enemies.png")
	for i := 0; i < 2; i++ {
		// Add idle frames.
		for offset := 0; offset < 3; offset++ {
			x, y := offset, 12
			if i == 1 {
				y += 3
			}
			pX, pY := x*16, y*16
			r := image.Rect(pX, pY, pX+16, pY+16)
			img := playerImage.SubImage(r).(*ebiten.Image)
			if i == 0 {
				g.playerPinkFrames = append(g.playerPinkFrames, img)
			} else {
				g.playerGreenFrames = append(g.playerGreenFrames, img)
			}
		}

		// Add walk frames.
		for offset := 0; offset < 4; offset++ {
			x, y := offset*3, 13
			if i == 1 {
				y += 3
			}
			pX, pY := x*16, y*16
			r := image.Rect(pX, pY, pX+16, pY+16)
			img := playerImage.SubImage(r).(*ebiten.Image)
			if i == 0 {
				g.playerPinkFrames = append(g.playerPinkFrames, img)
			} else {
				g.playerGreenFrames = append(g.playerGreenFrames, img)
			}
		}
	}
	g.playerImg = g.playerGreenFrames[0]

	g.initialized = true
}

func (g *Game) drawScaled(screen *ebiten.Image, message string, x float64, y float64, scale float64) {
	g.offscreenImg.Clear()
	ebitenutil.DebugPrint(g.offscreenImg, message)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	screen.DrawImage(g.offscreenImg, op)
}

func (g *Game) SetSeed(seed int64) {
	g.seed = seed
	g.manualSeed = g.seed != 0
}

func (g *Game) SetMute(mute bool) {
	g.mute = mute
}

func (g *Game) SetFullscreen(fullscreen bool) {
	g.fullscreen = fullscreen
}

func (g *Game) SetZoomOut(zoomOut bool) {
	g.zoomOut = zoomOut
}

func (g *Game) SetDebug(debug int) {
	g.debug = debug
}

func (g *Game) Layout(outsideWidth int, outsideHeight int) (screenWidth int, screenHeight int) {
	if !g.initialized {
		g.initialize()
	}
	return screenW, screenH
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt) {
		g.fullscreen = !g.fullscreen
		ebiten.SetFullscreen(g.fullscreen)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyM) && ebiten.IsKeyPressed(ebiten.KeyControl) {
		g.mute = !g.mute
		if g.mute {
			g.musicPlayer.Pause()
		} else {
			g.musicPlayer.Play()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyS) && ebiten.IsKeyPressed(ebiten.KeyControl) {
		g.inputMode = true
		g.inputText = ""
	}

	if g.inputMode && ebiten.IsKeyPressed(ebiten.KeyEscape) {
		g.inputMode = false
		return nil
	}

	if g.inputMode {
		for _, r := range ebiten.AppendInputChars(nil) {
			switch r {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				g.inputText += string(r)
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			l := len(g.inputText)
			if l > 0 {
				g.inputText = g.inputText[:l-1]
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			v, err := strconv.ParseInt(g.inputText, 10, 64)
			if err != nil {
				v = 0
			}
			g.seed = v
			g.manualSeed = g.seed != 0

			g.gameOver = true
			g.initialize()
			g.gameOver = false
			return nil
		}
	}

	if !g.gameOver && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		go playSound("pause", 1)
		g.pause = !g.pause
		if g.pause && g.musicPlayer.IsPlaying() {
			g.musicPlayer.Pause()
			g.pauseMusic = true
		} else if !g.pause && g.pauseMusic {
			g.musicPlayer.Play()
			g.pauseMusic = false
		}
	}

	if runtime.GOARCH != "wasm" && ebiten.IsKeyPressed(ebiten.KeyEscape) {
		g.exitTick++
		if g.exitTick == 90 {
			os.Exit(0)
			return nil
		}
	} else if g.exitTick != 0 {
		g.exitTick = 0
	}

	if g.gameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeyR) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || len(inpututil.AppendJustPressedTouchIDs(nil)) != 0 {
			g.initialize()
			g.gameOver = false
		}

		g.tick++
		if g.tick == 60 {
			g.tick = 0
		}

		g.gameOverTick++
		if g.gameOverTick == 120 {
			g.gameOverTick = 0
			g.gameOverMsg = !g.gameOverMsg
		}
		return nil
	}

	if g.pause {
		g.tick++
		if g.tick == 60 {
			g.tick = 0
		}
		return nil
	}

	if g.retryTick == 0 && (inpututil.IsKeyJustPressed(ebiten.KeyR) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.IsKeyJustPressed(ebiten.KeyDelete)) {
		g.retryTick = 1
	}
	if g.retryTick != 0 {
		if ebiten.IsKeyPressed(ebiten.KeyR) || ebiten.IsKeyPressed(ebiten.KeyBackspace) || ebiten.IsKeyPressed(ebiten.KeyDelete) {
			g.retryTick++
			if g.retryTick == 180 {
				go playSound("die", 1)
				g.gameOver = true
				g.initialize()
				g.gameOver = false
				return nil
			}
		} else {
			g.retryTick = 0
		}
	}

	const gravity = 0.05

	near := g.p.Object.SelectTouchingCells(1).FilterShapes()
	nearGround := near.ByTags(tagGround)
	nearCreeps := near.ByTags(tagCreep)

	/*
		var nearGround resolv.ShapeCollection
		var nearCreeps resolv.ShapeCollection
		if g.lastCell != nil {
			nearGround = g.lastCell.solids
			nearCreeps = g.lastCell.creepShapes
		}
	*/

	// Handle player input.
	pressedJump := inpututil.IsKeyJustPressed(ebiten.KeyW) || inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	if !pressedJump {
		pressedJump = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
		if !pressedJump {
			pressedJump = len(inpututil.AppendJustPressedTouchIDs(nil)) != 0
		}
	}
	if pressedJump {
		const bounceThreshold = 16
		const maxBounce = 1
		var handled bool
		for i := 0; i < 2; i++ {
			if handled {
				break
			}
			startPos := g.p.Object.Position().Add(resolv.NewVector(0, 16))
			if i == 0 {
				startPos = startPos.Add(resolv.NewVector(-8, 0))
			} else {
				startPos = startPos.Add(resolv.NewVector(8, 0))
			}
			resolv.LineTest(resolv.LineTestSettings{
				Start:       startPos,
				End:         startPos.Add(resolv.NewVector(0, 32)),
				TestAgainst: nearGround,
				OnIntersect: func(set resolv.IntersectionSet, index, max int) bool {
					if set.MTV.Y >= bounceThreshold {
						return true
					}

					vY := g.p.MinVelY
					if g.p.VelY < 0 {
						vY += g.p.MinVelY
					}
					if vY > -4 {
						vY = -4
					}
					g.p.VelY = -math.Abs(g.p.LastVelY) + vY
					if g.p.VelY < -maxVelY {
						g.p.VelY = -maxVelY
					}
					g.p.Object.Move(0, g.p.VelY)
					g.p.Grounded = 0
					g.highestVelocityAwarded = false

					pct := -g.p.VelY / float64(maxVelY)
					go playSound("jump", 1+2*pct)

					handled = true
					return false
				},
			})
		}
	}

	// TODO Prototyping.
	if ebiten.IsKeyPressed(ebiten.KeySpace) && ebiten.IsKeyPressed(ebiten.KeyShift) {
		g.p.VelY -= 0.25
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyD) && ebiten.IsKeyPressed(ebiten.KeyControl) && ebiten.IsKeyPressed(ebiten.KeyShift) {
		g.debug++
		if g.debug > maxDebug {
			g.debug = 0
		}
	}

	// Toggle player color.
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) || (inpututil.IsKeyJustPressed(ebiten.KeyC) && ebiten.IsKeyPressed(ebiten.KeyControl)) {
		g.p.Pink = !g.p.Pink
		if !g.p.Pink {
			g.playerImg = g.playerGreenFrames[g.p.Idle]
		} else {
			g.playerImg = g.playerPinkFrames[g.p.Idle]
		}
	}

	if g.p.VelY < -maxVelY {
		g.p.VelY = -maxVelY
	}

	absVelocity := math.Abs(g.p.VelY)
	if absVelocity > g.highestVelocity {
		g.highestVelocity = absVelocity
		if !g.highestVelocityAwarded {
			go playSound("score2", 1)
			g.highestVelocityAwarded = true
			g.statusHighestVelocity = 60 * 5
		}
	}

	if g.p.Grounded != 0 {
		g.p.Grounded--
		if g.p.Grounded == 0 {
			g.p.LastVelY = 0
			g.p.MinVelY = 0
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

	if g.p.VelY > g.p.MinVelY {
		g.p.MinVelY = g.p.VelY
	}

	// Prototyping.
	touchIDs := ebiten.AppendTouchIDs(nil) // TODO optimize
	var pressLeft, pressRight bool
	x := -1
	if len(touchIDs) != 0 {
		x, _ = ebiten.TouchPosition(touchIDs[0])
	} else if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		x, _ = ebiten.CursorPosition()
	}
	if x >= 0 {
		const clickMargin = 8
		if x <= screenW/2-clickMargin {
			pressLeft = true
		} else if x >= screenW/2+clickMargin {
			pressRight = true
		}
	} else {
		pressLeft = ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft)
		pressRight = ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight)
	}
	if pressLeft {
		g.p.VelX -= 0.1
		if !pressRight {
			g.p.Direction = true
		}
	}
	if pressRight {
		g.p.VelX += 0.1
		if !pressLeft {
			g.p.Direction = false
		}
	}

	// Handle creep collisions.
	g.p.Object.IntersectionTest(resolv.IntersectionTestSettings{
		TestAgainst: nearCreeps,
		OnIntersect: func(set resolv.IntersectionSet) bool {
			creep := set.OtherShape.Data().(*creep)
			if creep.dead {
				return true
			}
			hitSound := fmt.Sprintf("hit%d", rand.IntN(10))
			go playSound(hitSound, 1)
			g.score += creep.hit(g.p.VelY, g.p.LastVelY)
			return false
		},
	})

	if g.score > g.highestScore {
		g.highestScore = g.score
		if !g.highestScoreAwarded {
			go playSound("score1", 1)
			g.highestScoreAwarded = true
			g.statusHighestScore = 60 * 5
		}
	}

	checkVec := resolv.NewVector(0, g.p.VelY)

	// Handle ground collisions.
	g.p.Object.ShapeLineTest(resolv.ShapeLineTestSettings{
		Vector:      checkVec,
		TestAgainst: nearGround,
		OnIntersect: func(set resolv.IntersectionSet, index, max int) bool {
			if g.p.VelY > 0 && set.Intersections[0].Normal.Y < 0 { // Hit ground.
				if g.p.Grounded == 0 {
					g.p.MinVelY = 0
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
	if g.p.VelY < 0 {
		height := 9.5*16 - float64(g.cellY*cellH) - g.p.Object.Position().Y
		if height > g.highestHeight {
			g.highestHeight = height
			if !g.highestHeightAwarded {
				go playSound("score3", 1)
				g.highestHeightAwarded = true
				g.statusHighestHeight = 60 * 5
			}
		}
	}

	if g.cellY >= 0 && g.p.Object.Position().Y >= lavaY {
		g.gameOver = true
		g.p.VelY = 0
		go playSound("die", 1)
	}

	if !g.zoomOut {
		vY := math.Abs(g.p.VelY) - 0.5
		if vY < 0 {
			vY = 0
		}
		scale := float64(1)
		if vY != 0 {
			scale = float64(5) / vY
			if scale < 0.5 {
				scale = 0.5
			} else if scale > 1 {
				scale = 1
			}
		}
		g.camScaleTarget = scale

		delta := g.camScaleTarget - g.camScale
		if delta != 0 {
			if delta < 0 {
				g.camScale += delta * 0.005
			} else {
				g.camScale += delta * 0.1
			}
			if delta < 0 {
				if g.camScale < g.camScaleTarget {
					g.camScale = g.camScaleTarget
				}
			} else {
				if g.camScale > g.camScaleTarget {
					g.camScale = g.camScaleTarget
				}
			}
		}
	}

	playerPos := g.p.Object.Position()
	g.camX, g.camY = playerPos.X, playerPos.Y

	// Update center cell coordinates. Nine cells are visible at once:
	// one center cell and eight neighbors.
	pos := g.p.Object.Position()
	pX, pY := pos.X, pos.Y
	if pX < 0 {
		g.cellX--
		g.p.Object.SetX(cellW + pX)
	} else if pX >= cellW {
		g.cellX++
		g.p.Object.SetX(pX - cellW)
	}
	if pY < 0 {
		g.cellY--
		g.p.Object.SetY(cellH + pY)
	} else if pY >= cellH {
		g.cellY++
		g.p.Object.SetY(pY - cellH)
	}

	// Update list of visible cells.
	var visible [9]*levelCell
	var i int
	for y := -1; y <= 1; y++ {
		for x := -1; x <= 1; x++ {
			cellX, cellY := g.cellX+x, g.cellY+y
			cellPos := fmt.Sprintf("%d,%d", cellX, cellY)
			if g.cells[cellPos] == nil {
				c := newCell(g.seed, cellX, cellY)
				if cellY < 0 {
					c.generate()
				}
				g.cells[cellPos] = c
			}
			if y == 0 && x == 0 && g.cells[cellPos] != g.lastCell {
				if g.lastCell != nil {
					g.lastCell.space.Remove(g.p.Object)
				}
				g.lastCell = g.cells[cellPos]
				g.cells[cellPos].space.Add(g.p.Object)
			}
			visible[i] = g.cells[cellPos]
			visible[i].offsetX, visible[i].offsetY = float64(x)*cellW, float64(y)*cellH
			i++
		}
	}
	g.visible = visible

	playerPos = g.p.Object.Position()
	g.camX, g.camY = playerPos.X, playerPos.Y

	g.camOffsetX = -g.camX*g.camScale + screenW/2
	g.camOffsetY = -g.camY*g.camScale + screenH/2

	// Update creeps.
	for _, cell := range g.visible {
		if cell == nil {
			continue
		}
		remove := -1
		for i, creep := range cell.creeps {
			if creep.dead {
				if creep.velY < maxVelY {
					creep.velY += gravity * 2
				}
				pos := creep.obj.Position()
				y := pos.Y + creep.velY
				creep.obj.SetY(y)
				if remove == -1 && y > cellH*3+16 { // Dead creep has moved completely out of the potential cell viewport.
					remove = i
				}
				continue
			}
			if creep.t == creepDynamicAir {
				pos := creep.obj.Position()
				if creep.flyDirection {
					pos.X += 0.5
					if math.Abs(pos.X-creep.startPosition) == creep.maxDistance || pos.X > cellW-64 {
						creep.flyDirection = false
					}
				} else {
					pos.X -= 0.5
					if math.Abs(pos.X-creep.startPosition) == creep.maxDistance || pos.X < 64 {
						creep.flyDirection = true
					}
				}
				creep.obj.SetPosition(pos.X, pos.Y)
			}
		}
		// Remove offscreen dead creeps.
		if remove != -1 {
			cell.space.Remove(cell.creeps[remove].obj)
			cell.creeps = append(cell.creeps[:remove], cell.creeps[remove+1:]...)
		}
	}

	if g.p.Grounded != 0 && g.tick%30 == 0 {
		const idleFrames = 3
		g.p.Idle++
		if g.p.Idle == idleFrames {
			g.p.Idle = 0
		}
		if !g.p.Pink {
			g.playerImg = g.playerGreenFrames[g.p.Idle]
		} else {
			g.playerImg = g.playerPinkFrames[g.p.Idle]
		}
	}

	if g.score > g.scoreDisplay {
		delta := (g.score - g.scoreDisplay) / 10
		if delta < 1 {
			delta = 1
		}
		g.scoreDisplay += delta
	}

	if g.statusHighestVelocity != 0 {
		g.statusHighestVelocity--
	} else if g.statusHighestHeight != 0 {
		g.statusHighestHeight--
	} else if g.statusHighestScore != 0 {
		g.statusHighestScore--
	}

	g.tick++
	if g.tick == 60 {
		g.tick = 0
	}
	return nil
}

func (g *Game) drawSprite(newOp func(baseOp *ebiten.DrawImageOptions) *ebiten.DrawImageOptions, baseOp *ebiten.DrawImageOptions, screen *ebiten.Image, img *ebiten.Image, x float64, y float64) {
	op := newOp(baseOp)
	op.GeoM.Translate(x, y)
	op.GeoM.Scale(g.camScale, g.camScale)
	op.GeoM.Translate(g.camOffsetX, g.camOffsetY)
	tx, ty := op.GeoM.Element(0, 2), op.GeoM.Element(1, 2)
	if offscreen(tx, ty) {
		return
	}
	screen.DrawImage(img, op)
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.drawTick == g.tick {
		return
	}
	g.drawTick = g.tick

	playerPos := g.p.Object.Position()

	newOp := func(baseOp *ebiten.DrawImageOptions) *ebiten.DrawImageOptions {
		op := baseOp
		if op == nil {
			op = &ebiten.DrawImageOptions{}
		}
		if g.pause {
			op.ColorM.ChangeHSV(0, 0, 1)
		}
		return op
	}

	if g.gameOver {
		screen.Fill(lavaColor)
	} else {
		// Draw background.
		for i := 0; i < 3; i++ {
			bgOp := newOp(nil)
			bgOp.GeoM.Scale(2, 2)
			tX, tY := -g.p.VelX, -g.p.VelY
			if tX > 2 {
				tX = 2
			}
			tX, tY = tX/float64(3-i), tY/float64(3-i)
			if tY > 22 {
				tY = 22
			}
			bgOp.GeoM.Translate(-2+tX, -22+tY)
			screen.DrawImage(g.backgroundImages[i], bgOp)
		}

		for _, drawTileID := range allTileIDs {
			img := g.tileImages[drawTileID]
			for _, cell := range g.visible {
				if cell == nil {
					continue
				}
				// Draw tiles.
				for _, tileCoords := range cell.paintTiles[drawTileID] {
					spriteX, spriteY := cell.offsetX+float64(tileCoords[0]*16), cell.offsetY+float64(tileCoords[1]*16)
					g.drawSprite(newOp, nil, screen, img, spriteX, spriteY)
				}
			}
		}

		creepTileIDs := []uint32{
			13, 28,
		}
		for _, drawTileID := range creepTileIDs {
			img := g.tileImages[drawTileID]
			for _, cell := range g.visible {
				// Draw creeps.
				for _, creep := range cell.creeps {
					if creep.tileID != drawTileID {
						continue
					}
					baseOp := &ebiten.DrawImageOptions{}
					if creep.flyDirection {
						baseOp.GeoM.Scale(-1, 1)
						baseOp.GeoM.Translate(16, 0)
					}
					if creep.dead {
						baseOp.GeoM.Scale(1, -1)
						baseOp.GeoM.Translate(0, 24) // Translate image near original position after flipping.
					}
					pos := creep.obj.Position()
					spriteX, spriteY := cell.offsetX+pos.X-8, cell.offsetY+pos.Y-8
					g.drawSprite(newOp, baseOp, screen, img, spriteX, spriteY)
				}
			}
		}

		// Draw player.
		baseOp := &ebiten.DrawImageOptions{}
		if g.p.Direction {
			baseOp.GeoM.Scale(-1, 1)
			baseOp.GeoM.Translate(16, 0)
		}
		var playerSprite *ebiten.Image
		if g.p.Grounded == 0 {
			frame := 5
			if g.p.VelY >= 0 {
				frame = 6
			} else if g.p.VelY >= -1.5 {
				frame = 3
			} else if g.p.VelY >= -8 {
				frame = 4
			}
			if !g.p.Pink {
				//screen.DrawImage(g.playerGreenFrames[frame], playerOp)
				playerSprite = g.playerGreenFrames[frame]
			} else {
				//screen.DrawImage(g.playerPinkFrames[frame], playerOp)
				playerSprite = g.playerPinkFrames[frame]
			}
		} else {
			//screen.DrawImage(g.playerImg, playerOp)
			playerSprite = g.playerImg
		}
		g.drawSprite(newOp, baseOp, screen, playerSprite, playerPos.X-8, playerPos.Y-8)

		// Draw lava.
		if g.cellY >= 0 {
			startY := int(lavaY - g.camY + screenH/2)
			if startY < screenH {
				lavaRect := image.Rect(0, startY, screenW, screenH)
				screen.SubImage(lavaRect).(*ebiten.Image).Fill(lavaColor)
			}
		}
	}

	if g.retryTick >= 30 {
		pct := float32(g.retryTick-30) / float32(150)
		g.offscreenImg.Clear()
		g.offscreenImg.Fill(lavaColor)
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(pct)
		screen.DrawImage(g.offscreenImg, op)
	}

	const labelMargin = 3

	// Draw height.
	label := g.printer.Sprintf("%d FT", (9.5*16-g.cellY*cellH-int(playerPos.Y))/6)
	g.drawScaled(screen, label, labelMargin, -2, 2)

	// Draw velocity.
	label = g.printer.Sprintf("%.0f", g.p.VelY/6*60)
	if g.p.VelY == 0 {
		label = "+0"
	} else if g.p.VelY > 0 {
		label = "+" + label
	}
	label += " FT/S"
	labelX := float64(screenW - len(label)*12)
	g.drawScaled(screen, label, labelX-labelMargin-2, -2, 2)

	// Draw score.
	label = g.printer.Sprintf("%d", g.scoreDisplay)
	g.drawScaled(screen, label, labelMargin, screenH-28-2, 2)

	label = ""
	if g.inputMode {
		label = fmt.Sprintf("SEED %s_", g.inputText)
	} else if g.gameOver && g.gameOverTick < 90 { // Draw game over message.
		if !g.gameOverMsg {
			label = "GAME OVER"
		} else {
			label = "PRESS R TO RESTART"
		}
	} else if g.statusHighestVelocity != 0 {
		label = g.printer.Sprintf("NEW SPEED RECORD %.0f FT/S", g.highestVelocity/6*60)
	} else if g.statusHighestHeight != 0 {
		label = g.printer.Sprintf("NEW HEIGHT RECORD %.0f FT", g.highestHeight/6)
	} else if g.statusHighestScore != 0 {
		label = g.printer.Sprintf("NEW SCORE RECORD %d", g.highestScore)
	}
	if label != "" {
		labelX := float64(screenW - len(label)*12)
		g.drawScaled(screen, label, labelX-labelMargin-2, screenH-28-2, 2)
	}

	const debugX, debugY = 3, 26
	if g.debug == 0 {
		return
	} else if g.debug == 1 {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS %.0f\nTPS %.0f", ebiten.ActualFPS(), ebiten.ActualTPS()), debugX, debugY)
		return
	}
	const thickness = 2
	for _, cell := range g.visible {
		if cell == nil {
			continue
		}
		c := color.RGBA{60, 60, 60, 255}
		if cell == g.lastCell {
			c = color.RGBA{255, 255, 255, 255}
		}
		cell.space.ForEachShape(func(shape resolv.IShape, index, maxCount int) bool {
			pos := shape.Position()
			x, y := g.camOffsetX+(cell.offsetX+pos.X)*g.camScale, g.camOffsetY+(cell.offsetY+pos.Y)*g.camScale
			if offscreen(x, y) {
				return true
			}
			switch o := shape.(type) {
			case *resolv.Circle:
				vector.StrokeCircle(screen, float32(x), float32(y), float32(o.Radius()), thickness, c, false)
			case *resolv.ConvexPolygon:
				drawColor := c
				tags := shape.Tags()
				if cell == g.lastCell {
					if tags.Has(tagGround) {
						drawColor = debugGroundColor
					} else if tags.Has(tagCreep) {
						drawColor = debugCreepColor
					}
				}
				for _, l := range o.Lines() {
					vector.StrokeLine(screen, float32(g.camOffsetX+(cell.offsetX+l.Start.X)*g.camScale), float32(g.camOffsetY+(cell.offsetY+l.Start.Y)*g.camScale), float32(g.camOffsetX+(cell.offsetX+l.End.X)*g.camScale), float32(g.camOffsetY+(cell.offsetY+l.End.Y)*g.camScale), thickness, drawColor, false)
				}
			}
			return true
		})
	}

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("POS %.1f,%.1f\nVEL %.1f,%.1f\nCEL %d,%d\nFPS %.0f\nTPS %.0f", g.p.Object.Position().X, g.p.Object.Position().Y, g.p.VelX, g.p.VelY, g.cellX, g.cellY, ebiten.ActualFPS(), ebiten.ActualTPS()), debugX, debugY)
}

func rectOverlaps(r1 image.Rectangle, r2 image.Rectangle) bool {
	return !r1.Empty() && !r2.Empty() &&
		r2.Min.X <= r1.Max.X && r1.Min.X <= r2.Max.X &&
		r2.Min.Y <= r1.Max.Y && r1.Min.Y <= r2.Max.Y
}

func offscreen(x float64, y float64) bool {
	const margin = 16
	return x < -margin || x > screenW+margin || y < -margin || y > screenH+margin
}
