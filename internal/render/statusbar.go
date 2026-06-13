package render

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// DrawStatus renders the status bar at the bottom of the terminal window.
func (r *Renderer) DrawStatus(generation uint64, population int, running bool, fps float64) {
	if !r.ShowStatus {
		return
	}
	width, height := r.Screen.Size()
	statusRow := height - 1

	statusStyle := tcell.StyleDefault.Background(tcell.ColorDarkBlue).Foreground(tcell.ColorWhite)

	runningStr := "NO"
	if running {
		runningStr = "YES"
	}

	statusText := fmt.Sprintf(" Gen: %d | Pop: %d | Run: %s | %.1f FPS | [Space] Play/Pause | [N] Step | [C] Clear | [R] Random | [G] Glider | [P] Pulsar | [WASD] Pan | [+/-] Speed | [H] Status | [T] Dots | [Esc] Quit",
		generation,
		population,
		runningStr,
		fps,
	)

	for x := 0; x < width; x++ {
		var rVal rune = ' '
		if x < len(statusText) {
			rVal = rune(statusText[x])
		}
		r.Screen.SetContent(x, statusRow, rVal, nil, statusStyle)
	}
}
