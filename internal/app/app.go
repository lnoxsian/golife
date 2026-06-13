package app

import (
	"time"

	"github.com/lnoxsian/golife/internal/life"
	"github.com/lnoxsian/golife/internal/render"
)

// Config holds the configuration options for the Game of Life.
type Config struct {
	Width   int
	Height  int
	FPS     int
	Random  bool
	Pattern string
	Wrap    bool
}

// App represents the Game of Life application state.
type App struct {
	World      *life.World
	Renderer   *render.Renderer
	Running    bool
	Generation uint64
	Population int
	TickRate   time.Duration
	shouldQuit bool
}

// NewApp creates a new App instance.
func NewApp(cfg Config) (*App, error) {
	world := life.NewWorld(cfg.Width, cfg.Height)
	world.Wrap = cfg.Wrap

	if cfg.Random {
		world.Randomize()
	} else if cfg.Pattern != "" {
		cx := cfg.Width / 2
		cy := cfg.Height / 2
		if !life.LoadPatternByName(world, cfg.Pattern, cx, cy) {
			err := life.LoadRLE(world, cfg.Pattern, cx, cy)
			if err != nil {
				return nil, err
			}
		}
	}

	renderer, err := render.NewRenderer()
	if err != nil {
		return nil, err
	}

	tickRate := 100 * time.Millisecond
	if cfg.FPS > 0 {
		tickRate = time.Duration(1000/cfg.FPS) * time.Millisecond
	}

	return &App{
		World:    world,
		Renderer: renderer,
		Running:  false, // Start paused
		TickRate: tickRate,
	}, nil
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
