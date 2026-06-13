package app

import (
	"time"

	"github.com/gdamore/tcell/v2"
)

// Run runs the application, setting up rendering, mouse tracking, event polling,
// and the simulation step ticker.
func (a *App) Run() error {
	if err := a.Renderer.Init(); err != nil {
		return err
	}
	defer a.Renderer.Close()

	a.Renderer.Screen.EnableMouse()
	a.InitWorld()
	if !a.AutoScale {
		a.Renderer.Center(a.World.Width, a.World.Height)
	}
	a.Render()

	events := make(chan tcell.Event)
	go func() {
		for {
			events <- a.Renderer.Screen.PollEvent()
		}
	}()

	ticker := time.NewTicker(a.TickRate)
	defer ticker.Stop()

	lastTickRate := a.TickRate

	for !a.shouldQuit {
		if a.TickRate != lastTickRate {
			ticker.Stop()
			ticker = time.NewTicker(a.TickRate)
			lastTickRate = a.TickRate
		}

		select {
		case <-ticker.C:
			if a.Running {
				a.World.Step()
				a.Generation++
				a.Render()
			}
		case ev := <-events:
			if ev == nil {
				continue
			}
			a.HandleEvent(ev)
			a.Render()
		}
	}

	return nil
}
