package app

import (
	"github.com/gdamore/tcell/v2"
	"github.com/lnoxsian/golife/internal/input"
)

// HandleEvent delegates incoming tcell events to the appropriate input handlers.
func (a *App) HandleEvent(event tcell.Event) {
	switch ev := event.(type) {
	case *tcell.EventResize:
		a.Renderer.Screen.Sync()
		a.UpdateWorldSize()
	case *tcell.EventKey:
		input.HandleKey(a, ev)
	case *tcell.EventMouse:
		zoomDelta := input.HandleMouse(a.World, ev, a.Renderer.OffsetX, a.Renderer.OffsetY, a.Renderer.Zoom)
		if zoomDelta != 0 {
			a.Renderer.Zoom += zoomDelta
			if a.Renderer.Zoom < 1 {
				a.Renderer.Zoom = 1
			}
			a.UpdateWorldSize()
		}
	}
}
