package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	touchPadding       = 8
	touchGap           = 6
	touchMenuBarHeight = 56
)

var (
	touchButtonColor  = color.RGBA{0x22, 0x22, 0x30, 0xF0}
	touchButtonActive = color.RGBA{0x30, 0x60, 0xC0, 0xFF}
	touchButtonBorder = color.RGBA{0x70, 0x70, 0x88, 0xFF}
)

type touchRect struct {
	x, y, w, h float32
}

func (r touchRect) contains(x, y int) bool {
	px, py := float32(x), float32(y)
	return px >= r.x && px < r.x+r.w && py >= r.y && py < r.y+r.h
}

type touchButton struct {
	rect  touchRect
	label string
	key   uint8
}

type touchGameControls struct {
	gameArea image.Rectangle
	menu     touchRect
	keys     [16]touchButton
	visible  bool
}

func gameTouchLayout(width, height int) touchGameControls {
	layout := touchGameControls{gameArea: image.Rect(0, 0, max(width, 0), max(height, 0))}
	if width < 160 || height < 120 {
		return layout
	}
	layout.visible = true

	var x, y, size int
	if height >= width {
		size = min(width-2*touchPadding, height*45/100)
		x = (width - size) / 2
		y = height - touchPadding - size
		layout.gameArea = image.Rect(0, 0, width, max(y-touchPadding, 1))
	} else {
		size = min(height-2*touchPadding, width*42/100)
		x = width - touchPadding - size
		y = (height - size) / 2
		layout.gameArea = image.Rect(0, 0, max(x-touchPadding, 1), height)
	}

	size = max(size, 1)
	const menuWidth, menuHeight = 76, 38
	layout.menu = touchRect{
		x: touchPadding,
		y: touchPadding,
		w: min(menuWidth, float32(max(layout.gameArea.Dx()-2*touchPadding, 1))),
		h: menuHeight,
	}

	labels := [...]uint8{
		0x1, 0x2, 0x3, 0xC,
		0x4, 0x5, 0x6, 0xD,
		0x7, 0x8, 0x9, 0xE,
		0xA, 0x0, 0xB, 0xF,
	}
	cell := float32(size-3*touchGap) / 4
	for i, key := range labels {
		row, col := i/4, i%4
		layout.keys[i] = touchButton{
			rect: touchRect{
				x: float32(x) + float32(col)*(cell+touchGap),
				y: float32(y) + float32(row)*(cell+touchGap),
				w: cell,
				h: cell,
			},
			label: fmt.Sprintf("%X", key),
			key:   key,
		}
	}

	return layout
}

func menuTouchLayout(width, height int) [4]touchButton {
	if !touchMenuVisible(width, height) {
		return [4]touchButton{}
	}

	labels := [...]string{"Up", "Down", "Run", "Resume"}
	buttonWidth := float32(width-5*touchPadding) / 4
	y := float32(height-touchMenuBarHeight) + touchGap

	var buttons [4]touchButton
	for i, label := range labels {
		buttons[i] = touchButton{
			rect: touchRect{
				x: float32(touchPadding) + float32(i)*(buttonWidth+touchPadding),
				y: y,
				w: buttonWidth,
				h: touchMenuBarHeight - 2*touchGap,
			},
			label: label,
		}
	}
	return buttons
}

func touchMenuVisible(width, height int) bool {
	return width >= 200 && height >= 168
}

func (p *platform) updateTouches() {
	p.touchIDs = ebiten.AppendTouchIDs(p.touchIDs[:0])
	for id := range p.blockedTouches {
		if !touchIDPresent(p.touchIDs, id) {
			delete(p.blockedTouches, id)
		}
	}

	if !p.touchControls && len(p.touchIDs) > 0 {
		p.touchControls = true
		p.menu.touchControls = true
		for _, id := range p.touchIDs {
			p.blockTouch(id)
		}
	}
	if p.touchControls && len(p.touchIDs) == 0 && len(inpututil.AppendJustPressedKeys(nil)) > 0 {
		p.touchControls = false
		p.menu.touchControls = false
	}
}

func touchIDPresent(ids []ebiten.TouchID, target ebiten.TouchID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func (p *platform) blockTouch(id ebiten.TouchID) {
	if p.blockedTouches == nil {
		p.blockedTouches = make(map[ebiten.TouchID]bool)
	}
	p.blockedTouches[id] = true
}

func (p *platform) blockAllTouches() {
	for _, id := range p.touchIDs {
		p.blockTouch(id)
	}
}

// updateMenuTouches returns true when a touch changes the platform mode.
func (p *platform) updateMenuTouches() bool {
	buttons := menuTouchLayout(p.menu.width, p.menu.height)
	for _, id := range p.touchIDs {
		if p.blockedTouches[id] {
			continue
		}
		x, y := ebiten.TouchPosition(id)
		duration := inpututil.TouchPressDuration(id)
		for i, button := range buttons {
			if !button.rect.contains(x, y) {
				continue
			}

			switch i {
			case 0:
				if repeatedDuration(duration) {
					p.menu.moveCursor(-1)
				}
			case 1:
				if repeatedDuration(duration) {
					p.menu.moveCursor(1)
				}
			case 2:
				if duration == 1 && len(p.menu.filtered) > 0 {
					p.menu.err = p.start(p.menu.filtered[p.menu.cursor])
					return p.menu.err == nil
				}
			case 3:
				if duration == 1 && p.current != "" {
					p.resume()
					return true
				}
			}
		}
	}
	return false
}

// updateGameTouches returns true when the menu button changes the platform mode.
func (p *platform) updateGameTouches() bool {
	layout := gameTouchLayout(p.menu.width, p.menu.height)
	if !layout.visible {
		return false
	}
	for _, id := range p.touchIDs {
		if p.blockedTouches[id] {
			continue
		}
		x, y := ebiten.TouchPosition(id)
		if layout.menu.contains(x, y) && inpututil.TouchPressDuration(id) == 1 {
			p.toMenu()
			return true
		}
		for _, button := range layout.keys {
			if button.rect.contains(x, y) {
				p.chip8.setKey(button.key, true)
				break
			}
		}
	}
	return false
}

func repeatedDuration(duration int) bool {
	return duration == 1 || duration > keyRepeatDelay && (duration-keyRepeatDelay)%keyRepeatInterval == 0
}

func (p *platform) drawMenuTouchControls(screen *ebiten.Image) {
	for i, button := range menuTouchLayout(screen.Bounds().Dx(), screen.Bounds().Dy()) {
		enabled := i != 3 || p.current != ""
		p.drawTouchButton(screen, button, enabled, p.touching(button.rect))
	}
}

func (p *platform) drawGameTouchControls(screen *ebiten.Image) {
	layout := gameTouchLayout(screen.Bounds().Dx(), screen.Bounds().Dy())
	if !layout.visible {
		return
	}
	p.drawTouchButton(screen, touchButton{rect: layout.menu, label: "Menu"}, true, p.touching(layout.menu))
	for _, button := range layout.keys {
		p.drawTouchButton(screen, button, true, p.touching(button.rect))
	}
}

func (p *platform) touching(rect touchRect) bool {
	for _, id := range p.touchIDs {
		if p.blockedTouches[id] {
			continue
		}
		x, y := ebiten.TouchPosition(id)
		if rect.contains(x, y) {
			return true
		}
	}
	return false
}

func (p *platform) drawTouchButton(screen *ebiten.Image, button touchButton, enabled, active bool) {
	fill := touchButtonColor
	foreground := menuForeground
	if active && enabled {
		fill = touchButtonActive
	}
	if !enabled {
		foreground = menuDim
	}

	vector.FillRect(screen, button.rect.x, button.rect.y, button.rect.w, button.rect.h, fill, false)
	vector.StrokeRect(screen, button.rect.x, button.rect.y, button.rect.w, button.rect.h, 1, touchButtonBorder, false)

	width, height := text.Measure(button.label, p.menu.face, lineHeight)
	p.menu.line(
		screen,
		button.label,
		float64(button.rect.x)+(float64(button.rect.w)-width)/2,
		float64(button.rect.y)+(float64(button.rect.h)-height)/2,
		foreground,
	)
}
