package app

import (
	"time"

	"github.com/lnoxsian/golife/internal/life"
	"github.com/lnoxsian/golife/internal/render"
)

// Config holds the configuration options for the Game of Life.
type Config struct {
	Width     int
	Height    int
	FPS       int
	Random    bool
	Pattern   string
	Wrap      bool
	AutoScale bool
}

// App represents the Game of Life application state.
type App struct {
	World          *life.World
	Renderer       *render.Renderer
	Running        bool
	Generation     uint64
	Population     int
	TickRate       time.Duration
	AutoScale      bool
	shouldQuit     bool
	initialRandom  bool
	initialPattern string
}

// NewApp creates a new App instance.
func NewApp(cfg Config) (*App, error) {
	wWidth := cfg.Width
	wHeight := cfg.Height
	if cfg.AutoScale {
		wWidth = 10
		wHeight = 10
	}

	world := life.NewWorld(wWidth, wHeight)
	world.Wrap = cfg.Wrap

	renderer, err := render.NewRenderer()
	if err != nil {
		return nil, err
	}

	tickRate := 100 * time.Millisecond
	if cfg.FPS > 0 {
		tickRate = time.Duration(1000/cfg.FPS) * time.Millisecond
	}

	return &App{
		World:          world,
		Renderer:       renderer,
		Running:        false, // Start paused
		TickRate:       tickRate,
		AutoScale:      cfg.AutoScale,
		initialRandom:  cfg.Random,
		initialPattern: cfg.Pattern,
	}, nil
}

// UpdateWorldSize resizes the world to match the current terminal dimensions and zoom factor.
func (a *App) UpdateWorldSize() {
	if !a.AutoScale {
		return
	}
	sw, sh := a.Renderer.Screen.Size()
	gridHeight := sh - 1 // Leave room for status bar
	if gridHeight < 1 {
		gridHeight = 1
	}

	zoom := a.Renderer.Zoom
	if zoom < 1 {
		zoom = 1
	}

	targetW := sw / zoom
	targetH := gridHeight / zoom
	if targetW < 1 {
		targetW = 1
	}
	if targetH < 1 {
		targetH = 1
	}

	a.World.Resize(targetW, targetH)

	// Keep rendering aligned to edge
	a.Renderer.OffsetX = 0
	a.Renderer.OffsetY = 0
}

// InitWorld initializes the simulation grid state.
func (a *App) InitWorld() {
	if a.AutoScale {
		a.UpdateWorldSize()
	}

	if a.initialRandom {
		a.World.Randomize()
	} else if a.initialPattern != "" {
		cx := a.World.Width / 2
		cy := a.World.Height / 2
		if !life.LoadPatternByName(a.World, a.initialPattern, cx, cy) {
			_ = life.LoadRLE(a.World, a.initialPattern, cx, cy)
		}
	}
}


// ToggleRunning toggles the running/paused simulation state.
func (a *App) ToggleRunning() {
	a.Running = !a.Running
}

// StepSingle advances the simulation by a single generation when paused.
func (a *App) StepSingle() {
	if !a.Running {
		a.World.Step()
		a.Generation++
	}
}

// Clear clears the world state and resets generation.
func (a *App) Clear() {
	a.World.Clear()
	a.Generation = 0
}

// Randomize randomizes the world and resets generation.
func (a *App) Randomize() {
	a.World.Randomize()
	a.Generation = 0
}

// LoadPreset loads a preset pattern into the center of the world.
func (a *App) LoadPreset(name string) {
	cx := a.World.Width / 2
	cy := a.World.Height / 2
	life.LoadPatternByName(a.World, name, cx, cy)
}

// SpeedUp increases simulation speed by decreasing tick duration.
func (a *App) SpeedUp() {
	a.TickRate -= 10 * time.Millisecond
	if a.TickRate < 5*time.Millisecond {
		a.TickRate = 5 * time.Millisecond
	}
}

// SpeedDown decreases simulation speed by increasing tick duration.
func (a *App) SpeedDown() {
	a.TickRate += 10 * time.Millisecond
	if a.TickRate > 2000*time.Millisecond {
		a.TickRate = 2000 * time.Millisecond
	}
}

// PanLeft scrolls the viewport to the left.
func (a *App) PanLeft() {
	a.Renderer.PanLeft()
}

// PanRight scrolls the viewport to the right.
func (a *App) PanRight() {
	a.Renderer.PanRight()
}

// PanUp scrolls the viewport up.
func (a *App) PanUp() {
	a.Renderer.PanUp()
}

// PanDown scrolls the viewport down.
func (a *App) PanDown() {
	a.Renderer.PanDown()
}

// ToggleStatus toggles the status bar visibility and updates screen layout.
func (a *App) ToggleStatus() {
	a.Renderer.ShowStatus = !a.Renderer.ShowStatus
	if a.AutoScale {
		a.UpdateWorldSize()
	}
}

// ToggleGridDots toggles the rendering of the helper dots on empty cells.
func (a *App) ToggleGridDots() {
	a.Renderer.ShowGridDots = !a.Renderer.ShowGridDots
}

// Quit sets the flag to exit the application loop.
func (a *App) Quit() {
	a.shouldQuit = true
}

// Render calculates state and draws everything to the screen.
func (a *App) Render() {
	a.Population = a.World.Population()
	fps := 1.0 / a.TickRate.Seconds()

	a.Renderer.DrawGrid(a.World)
	a.Renderer.DrawStatus(a.Generation, a.Population, a.Running, fps)
	a.Renderer.Show()
}
