package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/usausamikann/4k_game/internal/chart"
)

const (
	pausePanelWidth  = 420
	pausePanelHeight = 280
	pausePanelX      = (screenWidth - pausePanelWidth) / 2
	pausePanelY      = (screenHeight - pausePanelHeight) / 2
)

var (
	changeKeysRect = image.Rect(pausePanelX+32, pausePanelY+143, pausePanelX+190, pausePanelY+172)
	resetKeysRect  = image.Rect(pausePanelX+200, pausePanelY+143, pausePanelX+388, pausePanelY+172)
)

func (g *game) applyBindings(keys [chart.LaneCount]ebiten.Key) {
	g.keys = keys
	g.keyMessage = "Key bindings saved"
	if err := saveBindings(g.configPath, keys); err != nil {
		g.keyMessage = "Applied for this run; save failed"
		log.Printf("save key bindings: %v", err)
	}
}

func (g *game) updatePauseControls() {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		p := image.Pt(x, y)
		switch {
		case p.In(changeKeysRect):
			if g.keyEditor.active {
				g.keyEditor.cancel()
				g.keyMessage = "Key change cancelled"
			} else {
				g.keyMessage = ""
				g.keyEditor.begin(len(inpututil.AppendPressedKeys(nil)) != 0)
			}
			// Do not capture the same update that opened the editor.
			return
		case p.In(resetKeysRect) && !g.keyEditor.active:
			g.applyBindings(defaultBindings())
			return
		}
	}
	if !g.keyEditor.active {
		return
	}
	edges := inpututil.AppendJustPressedKeys(nil)
	held := len(inpututil.AppendPressedKeys(nil)) != 0
	if g.keyEditor.capture(edges, held) {
		g.applyBindings(g.keyEditor.candidate)
	}
}

func drawPauseButton(screen *ebiten.Image, r image.Rectangle, label string, enabled bool) {
	fill := color.RGBA{R: 65, G: 76, B: 94, A: 255}
	if !enabled {
		fill = color.RGBA{R: 46, G: 50, B: 63, A: 255}
	}
	vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), fill, false)
	vector.StrokeRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 1, color.RGBA{R: 130, G: 138, B: 154, A: 255}, false)
	ebitenutil.DebugPrintAt(screen, label, r.Min.X+9, r.Min.Y+8)
}

// During capture, completed lanes remain subtly illuminated. Derive the
// color from nextLane so Backspace also restores the correct appearance.
func bindingLaneFill(editing bool, nextLane, lane int) color.RGBA {
	if editing {
		switch {
		case lane == nextLane:
			return color.RGBA{R: 65, G: 76, B: 94, A: 255}
		case lane < nextLane:
			return color.RGBA{R: 57, G: 67, B: 81, A: 255}
		}
	}
	return color.RGBA{R: 27, G: 34, B: 46, A: 255}
}

func (g *game) drawPause(screen *ebiten.Image) {
	vector.FillRect(screen, 0, 0, screenWidth, screenHeight, color.NRGBA{R: 8, G: 10, B: 14, A: 170}, false)
	vector.FillRect(screen, pausePanelX, pausePanelY, pausePanelWidth, pausePanelHeight, color.RGBA{R: 43, G: 48, B: 62, A: 255}, false)
	vector.StrokeRect(screen, pausePanelX, pausePanelY, pausePanelWidth, pausePanelHeight, 1, color.RGBA{R: 130, G: 138, B: 154, A: 255}, false)
	x, y := pausePanelX+32, pausePanelY
	ebitenutil.DebugPrintAt(screen, "PAUSE", x, y+18)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Speed: %g    SUDDEN+: %.1f", g.scroll.Speed, float64(g.sudden)/10), x, y+42)
	ebitenutil.DebugPrintAt(screen, "Key Binding (left to right)", x, y+70)
	for lane := 0; lane < chart.LaneCount; lane++ {
		bx := x + lane*91
		active := g.keyEditor.active && lane == g.keyEditor.nextLane
		key := g.keys[lane]
		name := bindingDisplayName(key)
		if g.keyEditor.active {
			name = "-"
			if lane < g.keyEditor.nextLane {
				name = bindingDisplayName(g.keyEditor.candidate[lane])
			}
		}
		fill := bindingLaneFill(g.keyEditor.active, g.keyEditor.nextLane, lane)
		vector.FillRect(screen, float32(bx), float32(y+89), 83, 43, fill, false)
		stroke := float32(1)
		if active {
			stroke = 3
		}
		vector.StrokeRect(screen, float32(bx), float32(y+89), 83, 43, stroke, noteColors[lane], false)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Lane %d", lane+1), bx+9, y+94)
		ebitenutil.DebugPrintAt(screen, name, bx+9, y+112)
	}
	label := "Change Keys"
	message := g.keyMessage
	help := "Esc: Resume"
	if g.keyEditor.active {
		label = "Cancel"
		help = "Esc: Cancel   Backspace: Previous lane"
		message = fmt.Sprintf("Press a key for Lane %d", g.keyEditor.nextLane+1)
		if g.keyEditor.waitRelease {
			message = "Release all keys"
		}
		if g.keyEditor.message != "" {
			message = g.keyEditor.message
		}
	}
	drawPauseButton(screen, changeKeysRect, label, true)
	drawPauseButton(screen, resetKeysRect, "Reset to DFJK", !g.keyEditor.active)
	ebitenutil.DebugPrintAt(screen, message, x, y+182)
	ebitenutil.DebugPrintAt(screen, "Exit (not available)    Retry (not available)", x, y+215)
	ebitenutil.DebugPrintAt(screen, help, x, y+247)
}
