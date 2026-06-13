package input

import (
	"github.com/gdamore/tcell/v2"
	"github.com/lnoxsian/golife/internal/life"
)

// HandleMouse processes mouse events and returns any zoom level change.
func HandleMouse(world *life.World, event *tcell.EventMouse, offsetX, offsetY, zoom int) (zoomDelta int) {
	sx, sy := event.Position()

	// Map screen coordinates to world coordinates
	wx := sx - offsetX
	wy := sy - offsetY
	if zoom > 1 {
		wx /= zoom
		wy /= zoom
	}

	buttons := event.Buttons()

	// Left click / drag
	if buttons&tcell.Button1 != 0 {
		// Paint cell as alive
		world.Set(wx, wy, true)
	}

	// Right click / drag
	if buttons&tcell.Button3 != 0 {
		// Erase cell (dead)
		world.Set(wx, wy, false)
	}

	// Wheel Up / Down for zoom
	if buttons&tcell.WheelUp != 0 {
		return 1
	}
	if buttons&tcell.WheelDown != 0 {
		return -1
	}

	return 0
}
