package main

import (
	"fmt"
	"image"
	"math"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Timers tick once per 60 Hz update, independently of the instruction rate.
const cyclesPerFrame = 10

const defaultScale = 12

// keyMap maps host keyboard keys onto the 16 keys of the CHIP-8 keypad.
// The original keypad was laid out as a 4x4 grid, which is conventionally
// mapped onto the left hand side of a QWERTY keyboard:
//
//	1 2 3 C        1 2 3 4
//	4 5 6 D   =>   Q W E R
//	7 8 9 E        A S D F
//	A 0 B F        Z X C V
var keyMap = map[ebiten.Key]uint8{
	ebiten.KeyDigit1: 0x1, ebiten.KeyDigit2: 0x2, ebiten.KeyDigit3: 0x3, ebiten.KeyDigit4: 0xC,
	ebiten.KeyQ: 0x4, ebiten.KeyW: 0x5, ebiten.KeyE: 0x6, ebiten.KeyR: 0xD,
	ebiten.KeyA: 0x7, ebiten.KeyS: 0x8, ebiten.KeyD: 0x9, ebiten.KeyF: 0xE,
	ebiten.KeyZ: 0xA, ebiten.KeyX: 0x0, ebiten.KeyC: 0xB, ebiten.KeyV: 0xF,
}

type mode int

const (
	modeMenu mode = iota
	modeRun
)

type platform struct {
	chip8   *chip8
	mode    mode
	menu    *menu
	current string

	pixels []byte
	frame  *ebiten.Image

	beep *audio.Player

	touchControls  bool
	touchIDs       []ebiten.TouchID
	blockedTouches map[ebiten.TouchID]bool
}

func newPlatform() (*platform, error) {
	m, err := newMenu()
	if err != nil {
		return nil, err
	}

	beep, err := audio.NewContext(sampleRate).NewPlayerF32(newSquareWave())
	if err != nil {
		return nil, fmt.Errorf("creating beep player: %w", err)
	}

	return &platform{
		mode:   modeMenu,
		menu:   m,
		pixels: make([]byte, int(videoWidth)*int(videoHeight)*4),
		frame:  ebiten.NewImage(int(videoWidth), int(videoHeight)),
		beep:   beep,
	}, nil
}

func (p *platform) close() error {
	return p.beep.Close()
}

func (p *platform) run() error {
	ebiten.SetWindowSize(int(videoWidth)*defaultScale, int(videoHeight)*defaultScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(p)
}

func (p *platform) start(name string) error {
	rom, resolved, err := romData(name)
	if err != nil {
		return err
	}

	c, err := newCHIP8(rom)
	if err != nil {
		return fmt.Errorf("loading %s: %w", resolved, err)
	}

	p.chip8 = c
	p.current = resolved
	p.resume()

	return nil
}

func (p *platform) resume() {
	p.blockAllTouches()
	p.mode = modeRun
	ebiten.SetWindowTitle("gochip-8 - " + strings.TrimSuffix(path.Base(p.current), romExt))
}

func (p *platform) toMenu() {
	p.blockAllTouches()
	p.mode = modeMenu
	p.beep.Pause()

	p.chip8.clearKeys()

	p.menu.open(p.current)
	ebiten.SetWindowTitle("gochip-8")
}

func (p *platform) Update() error {
	p.updateTouches()

	if p.mode == modeMenu {
		if p.updateMenuTouches() {
			return nil
		}

		switch rom, action := p.menu.update(); action {
		case menuStart:
			// A ROM that will not load is reported in the menu rather than
			// killing the process: the user can just pick another one.
			p.menu.err = p.start(rom)
		case menuResume:
			p.resume()
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		p.toMenu()
		return nil
	}
	p.chip8.tickTimers()

	for key, chipKey := range keyMap {
		p.chip8.setKey(chipKey, ebiten.IsKeyPressed(key))
	}
	if p.updateGameTouches() {
		return nil
	}

	for range cyclesPerFrame {
		if err := p.chip8.step(); err != nil {
			return err
		}
	}

	if p.chip8.soundActive() {
		if !p.beep.IsPlaying() {
			p.beep.Play()
		}
	} else if p.beep.IsPlaying() {
		p.beep.Pause()
	}

	return nil
}

func (p *platform) Draw(screen *ebiten.Image) {
	if p.mode == modeMenu {
		p.menu.draw(screen)
		if p.touchControls {
			p.drawMenuTouchControls(screen)
		}
		return
	}

	// Expand the 1-bit-per-pixel framebuffer into RGBA bytes.
	for i, pixel := range p.chip8.display() {
		var on byte
		if pixel {
			on = 0xFF
		}
		p.pixels[i*4] = on
		p.pixels[i*4+1] = on
		p.pixels[i*4+2] = on
		p.pixels[i*4+3] = 0xFF
	}
	p.frame.WritePixels(p.pixels)

	// Layout hands us the window's own resolution so the menu text is crisp,
	// which means the 64x32 framebuffer has to be scaled up here rather than
	// by ebiten. Scale by whole pixels only and centre the result: a
	// fractional scale makes some CHIP-8 pixels wider than others, which is
	// very visible on sprite edges.
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	area := image.Rect(0, 0, w, h)
	if p.touchControls {
		layout := gameTouchLayout(w, h)
		if layout.visible {
			area = layout.gameArea
		}
	}
	scale := math.Max(math.Floor(math.Min(float64(area.Dx())/float64(videoWidth), float64(area.Dy())/float64(videoHeight))), 1)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(
		float64(area.Min.X)+math.Floor((float64(area.Dx())-float64(videoWidth)*scale)/2),
		float64(area.Min.Y)+math.Floor((float64(area.Dy())-float64(videoHeight)*scale)/2),
	)
	screen.DrawImage(p.frame, op)

	if p.touchControls {
		p.drawGameTouchControls(screen)
	}
}

func (p *platform) Layout(outsideWidth, outsideHeight int) (int, int) {
	// The menu lays itself out against this rather than ebiten.WindowSize,
	// which reports 0x0 in a browser.
	p.menu.width, p.menu.height = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}
