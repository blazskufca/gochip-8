package main

import (
	"bytes"
	"fmt"
	"image/color"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gomono"
)

const (
	fontSize          = 16
	lineHeight        = fontSize * 1.5
	menuPadding       = 24
	keyRepeatDelay    = 30
	keyRepeatInterval = 3
)

var (
	menuBackground = color.RGBA{0x10, 0x10, 0x18, 0xFF}
	menuForeground = color.RGBA{0xE8, 0xE8, 0xE8, 0xFF}
	menuDim        = color.RGBA{0x80, 0x80, 0x90, 0xFF}
	menuHighlight  = color.RGBA{0x30, 0x60, 0xC0, 0xFF}
	menuError      = color.RGBA{0xE0, 0x60, 0x60, 0xFF}
)

type menu struct {
	face *text.GoTextFace

	roms     []string
	filtered []string
	filter   string

	cursor int
	top    int

	width, height int

	current string
	err     error

	touchControls bool
}

type menuAction int

const (
	menuNone menuAction = iota
	menuStart
	menuResume
)

// newMenu builds the picker. The font is the Go monospace face, which ships as
// TTF bytes inside golang.org/x/image, so there is no font file to embed and
// no external asset to load at runtime. That matters for a wasm build, where
// there is no filesystem to load one from.
func newMenu() (*menu, error) {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, fmt.Errorf("parsing font: %w", err)
	}

	m := &menu{
		face: &text.GoTextFace{Source: source, Size: fontSize},
		roms: embeddedROMs(),
		// Seeded with the initial window size so that paging works on the
		// first tick, before Layout has had a chance to report the real one.
		width:  int(videoWidth) * defaultScale,
		height: int(videoHeight) * defaultScale,
	}
	m.applyFilter()

	return m, nil
}

func (m *menu) update() (string, menuAction) {
	if chars := ebiten.AppendInputChars(nil); len(chars) > 0 {
		m.filter += string(chars)
		m.applyFilter()
	}

	if repeated(ebiten.KeyBackspace) && m.filter != "" {
		// Trimming a byte at a time would corrupt a multi byte rune.
		runes := []rune(m.filter)
		m.filter = string(runes[:len(runes)-1])
		m.applyFilter()
	}

	switch {
	case repeated(ebiten.KeyArrowDown):
		m.moveCursor(1)
	case repeated(ebiten.KeyArrowUp):
		m.moveCursor(-1)
	case repeated(ebiten.KeyPageDown):
		m.moveCursor(m.visibleRows())
	case repeated(ebiten.KeyPageUp):
		m.moveCursor(-m.visibleRows())
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		m.moveCursor(-len(m.filtered))
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		m.moveCursor(len(m.filtered))

	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		// Escape backs out one step at a time: first whatever has been typed
		// into the filter, then the menu itself.
		switch {
		case m.filter != "":
			m.filter = ""
			m.applyFilter()
		case m.current != "":
			return "", menuResume
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && len(m.filtered) > 0 {
		return m.filtered[m.cursor], menuStart
	}

	return "", menuNone
}

func (m *menu) open(current string) {
	m.current = current
	m.filter = ""
	m.applyFilter()

	for i, rom := range m.filtered {
		if rom == current {
			m.cursor = i
			m.ensureVisible()
			break
		}
	}
}

func (m *menu) applyFilter() {
	m.filtered = m.filtered[:0]
	needle := strings.ToLower(m.filter)
	for _, rom := range m.roms {
		if strings.Contains(strings.ToLower(rom), needle) {
			m.filtered = append(m.filtered, rom)
		}
	}

	m.cursor = 0
	m.top = 0
	m.err = nil
}

func (m *menu) moveCursor(delta int) {
	if len(m.filtered) == 0 {
		return
	}

	m.cursor = min(max(m.cursor+delta, 0), len(m.filtered)-1)
	m.ensureVisible()
}

func (m *menu) ensureVisible() {
	rows := m.visibleRows()
	m.top = min(m.top, m.cursor)
	if m.cursor >= m.top+rows {
		m.top = m.cursor - rows + 1
	}
	m.top = max(m.top, 0)
}

// visibleRows is how many list rows fit in the window, kept to at least one so
// the arithmetic in moveCursor stays sane in a very short window.
func (m *menu) visibleRows() int {
	listTop := menuPadding + lineHeight*2.5
	bottom := float64(m.height) - menuPadding - lineHeight
	if m.touchControls && touchMenuVisible(m.width, m.height) {
		bottom = float64(m.height - touchMenuBarHeight)
		if m.err != nil {
			bottom -= lineHeight
		}
	}
	return max(int((bottom-listTop)/lineHeight), 1)
}

func (m *menu) draw(screen *ebiten.Image) {
	screen.Fill(menuBackground)

	y := float64(menuPadding)

	m.line(screen, fmt.Sprintf("gochip-8  -  %d ROMs", len(m.roms)), menuPadding, y, menuDim)
	y += lineHeight

	filter := m.filter
	if filter == "" {
		filter = "(type to filter)"
	}
	m.line(screen, "filter: "+filter, menuPadding, y, menuForeground)
	y += lineHeight * 1.5

	rows := m.visibleRows()
	for i := m.top; i < min(m.top+rows, len(m.filtered)); i++ {
		fg := menuForeground
		if i == m.cursor {
			// The highlight is drawn behind the row rather than by inverting
			// the text, so the selected row stays readable at any font size.
			vector.FillRect(screen, menuPadding-8, float32(y)-2,
				float32(m.width)-2*menuPadding+16, lineHeight, menuHighlight, false)
		}

		rom := m.filtered[i]
		label := strings.TrimSuffix(path.Base(rom), romExt)
		if rom == m.current {
			// Mark what is paused behind the menu, so it is obvious which row
			// escape would take you back to.
			label = "> " + label
		}
		m.line(screen, label, menuPadding, y, fg)

		// The category is right aligned so the eye can scan the names.
		category := path.Dir(rom)
		w, _ := text.Measure(category, m.face, lineHeight)
		m.line(screen, category, float64(m.width)-menuPadding-w, y, menuDim)

		y += lineHeight
	}

	if len(m.filtered) == 0 {
		m.line(screen, "no ROM matches that filter", menuPadding, y, menuDim)
	}

	help, fg := "up/down select   enter run   esc clear filter", menuDim
	if m.current != "" {
		help = "up/down select   enter run   esc resume " +
			strings.TrimSuffix(path.Base(m.current), romExt)
	}
	if m.err != nil {
		help, fg = m.err.Error(), menuError
	}
	if m.touchControls && touchMenuVisible(m.width, m.height) {
		if m.err != nil {
			m.line(screen, help, menuPadding, float64(m.height-touchMenuBarHeight)-lineHeight, fg)
		}
		return
	}
	m.line(screen, help, menuPadding, float64(m.height)-menuPadding-lineHeight, fg)
}

func (m *menu) line(dst *ebiten.Image, s string, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, m.face, op)
}

func repeated(key ebiten.Key) bool {
	switch d := inpututil.KeyPressDuration(key); {
	case d == 1:
		return true
	case d > keyRepeatDelay:
		return (d-keyRepeatDelay)%keyRepeatInterval == 0
	default:
		return false
	}
}
