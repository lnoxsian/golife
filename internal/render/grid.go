package render

import (
	"github.com/gdamore/tcell/v2"
	"github.com/lnoxsian/golife/internal/life"
)

// DrawGrid renders the simulation grid to the screen.
func (r *Renderer) DrawGrid(world *life.World) {
	r.Screen.Clear()
	screenWidth, screenHeight := r.Screen.Size()
	gridHeight := screenHeight
	if r.ShowStatus {
		gridHeight = screenHeight - 1 // Last row reserved for status bar
	}

	aliveStyle := tcell.StyleDefault.Foreground(tcell.ColorGreen).Background(tcell.ColorBlack)
	deadStyle := tcell.StyleDefault.Foreground(tcell.ColorDarkSlateGray).Background(tcell.ColorBlack)

	for sy := 0; sy < gridHeight; sy++ {
		for sx := 0; sx < screenWidth; sx++ {
			// Calculate corresponding world coordinate
			wx := sx - r.OffsetX
			wy := sy - r.OffsetY

			if r.Zoom > 1 {
				wx /= r.Zoom
				wy /= r.Zoom
			}

			if world.Wrap {
				wx = (wx%world.Width + world.Width) % world.Width
				wy = (wy%world.Height + world.Height) % world.Height
			}

			if wx >= 0 && wx < world.Width && wy >= 0 && wy < world.Height {
				if world.Alive(wx, wy) {
					r.Screen.SetContent(sx, sy, '█', nil, aliveStyle)
				} else {
					if r.ShowGridDots {
						r.Screen.SetContent(sx, sy, '·', nil, deadStyle)
					} else {
						r.Screen.SetContent(sx, sy, ' ', nil, deadStyle)
					}
				}
			} else {
				// Outside the active universe
				r.Screen.SetContent(sx, sy, ' ', nil, deadStyle)
			}
		}
	}
}
