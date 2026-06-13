If your goal is a **professional-quality terminal Game of Life in Go**, I'd recommend building it as a **clean architecture project** with the simulation completely separated from rendering and input.

For a lightweight, interactive TUI with mouse support, the best stack is:

* Go 1.22+
* [tcell](https://github.com/gdamore/tcell?utm_source=chatgpt.com) for rendering and mouse/keyboard events
* Standard library for everything else

I would **not** use Bubble Tea unless you specifically want a full TUI framework. For Conway's Game of Life, `tcell` gives lower overhead and more direct control.

---

# Project Structure

```text
golife/
├── cmd/
│   └── golife/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   ├── events.go
│   │   └── loop.go
│   │
│   ├── life/
│   │   ├── world.go
│   │   ├── rules.go
│   │   ├── simulation.go
│   │   └── patterns.go
│   │
│   ├── render/
│   │   ├── screen.go
│   │   ├── grid.go
│   │   ├── statusbar.go
│   │   └── viewport.go
│   │
│   └── input/
│       ├── keyboard.go
│       └── mouse.go
│
├── assets/
│   └── patterns/
│       ├── glider.life
│       ├── gun.life
│       └── pulsar.life
│
├── go.mod
├── README.md
└── Makefile
```

---

# Core Data Model

Avoid storing cells as structs.

Use bit-packed rows.

```go
type World struct {
    Width  int
    Height int

    Current []uint64
    Next    []uint64
}
```

Each bit = one cell.

Example:

```go
Width = 128
Height = 64

Current:
[
  row0 bits,
  row1 bits,
  ...
]
```

Memory:

```text
128 * 64 = 8192 cells

8192 bits = 1024 bytes
```

Extremely small.

---

# World Functions

## world.go

```go
func NewWorld(w, h int) *World

func (w *World) Alive(x, y int) bool

func (w *World) Set(x, y int, alive bool)

func (w *World) Toggle(x, y int)

func (w *World) Clear()

func (w *World) Randomize()

func (w *World) SwapBuffers()
```

---

# Simulation Engine

## simulation.go

```go
func (w *World) Step()
```

Responsible for:

```text
count neighbors
apply rules
write to Next
swap buffers
```

---

## rules.go

```go
func CountNeighbors(
    world *World,
    x int,
    y int,
) int
```

Rule application:

```go
func NextState(
    alive bool,
    neighbors int,
) bool
```

---

# Fast Neighbor Counting

For simplicity:

```go
for dy := -1; dy <= 1; dy++ {
    for dx := -1; dx <= 1; dx++ {
```

For larger worlds:

Implement:

```go
func StepParallel(workers int)
```

using:

```go
runtime.NumCPU()
```

Partition rows.

---

# Rendering Layer

## screen.go

```go
type Renderer struct {
    Screen tcell.Screen

    OffsetX int
    OffsetY int

    Zoom int
}
```

---

Functions:

```go
func NewRenderer() (*Renderer, error)

func (r *Renderer) Init() error

func (r *Renderer) Close()

func (r *Renderer) Draw()

func (r *Renderer) Show()
```

---

# Grid Rendering

## grid.go

Functions:

```go
func (r *Renderer) DrawGrid(
    world *life.World,
)
```

---

Render alive cells:

```go
█
```

Dead:

```go
space
```

Example:

```go
screen.SetContent(
    x,
    y,
    '█',
    nil,
    aliveStyle,
)
```

---

# Status Bar

Bottom line:

```text
Generation: 1834
Population: 291
Running: YES
Speed: 10 FPS
```

Functions:

```go
func (r *Renderer) DrawStatus(
    generation uint64,
    population int,
    running bool,
)
```

---

# Viewport Support

Required for large worlds.

## viewport.go

```go
func (r *Renderer) PanLeft()

func (r *Renderer) PanRight()

func (r *Renderer) PanUp()

func (r *Renderer) PanDown()

func (r *Renderer) Center()
```

---

# Mouse Support

## mouse.go

Enable:

```go
screen.EnableMouse()
```

---

Functions:

```go
func HandleMouse(
    world *life.World,
    event *tcell.EventMouse,
)
```

Support:

### Left Click

Toggle cell

```text
dead -> alive
alive -> dead
```

---

### Drag

Paint cells

```text
click + drag
```

---

### Wheel Up

Zoom in

---

### Wheel Down

Zoom out

---

### Right Click

Erase cell

---

# Keyboard Support

## keyboard.go

Recommended controls:

```text
SPACE  Start/Pause
N      Single Step
C      Clear
R      Randomize
G      Load Glider
P      Load Pulsar

+      Faster
-      Slower

WASD   Pan

ESC    Quit
```

Functions:

```go
func HandleKey(
    app *App,
    event *tcell.EventKey,
)
```

---

# Application State

## app.go

```go
type App struct {
    World *life.World

    Renderer *render.Renderer

    Running bool

    Generation uint64

    Population int

    TickRate time.Duration
}
```

---

Functions:

```go
func NewApp() *App

func (a *App) Run()

func (a *App) Update()

func (a *App) Render()
```

---

# Main Event Loop

## loop.go

Pseudo:

```go
for {
    select {

    case <-ticker.C:

        if app.Running {
            app.World.Step()
            app.Generation++
        }

    default:

        event := screen.PollEvent()

        switch ev := event.(type) {

        case *tcell.EventKey:
            HandleKey(...)

        case *tcell.EventMouse:
            HandleMouse(...)
        }

        app.Render()
    }
}
```

---

# Pattern System

## patterns.go

```go
func LoadGlider(
    world *World,
    x int,
    y int,
)

func LoadPulsar(
    world *World,
    x int,
    y int,
)

func LoadGun(
    world *World,
    x int,
    y int,
)
```

Later:

```go
func LoadRLE(path string)
```

Support standard Life pattern files.

---

# Memory Optimization

Avoid:

```go
[][]bool
```

because:

```text
extra allocations
cache misses
```

Prefer:

```go
[]uint64
```

or

```go
[]byte
```

---

# Rendering Optimization

Don't redraw whole screen.

Track changed cells.

```go
type DirtyCell struct {
    X int
    Y int
}
```

Maintain:

```go
dirty []DirtyCell
```

Only redraw changes.

This dramatically improves performance.

---

# FPS / Timing

Use:

```go
time.NewTicker()
```

Default:

```go
100ms
```

= 10 FPS

Controls:

```text
+ = 5ms faster
- = 5ms slower
```

---

# CLI Flags

Use standard `flag`.

```bash
golife \
  --width 200 \
  --height 100 \
  --fps 20 \
  --random
```

Flags:

```go
--width
--height
--fps
--random
--pattern
--wrap
```

Struct:

```go
type Config struct {
    Width int
    Height int

    FPS int

    Random bool

    Pattern string

    Wrap bool
}
```

---

# Nice Extras

Add later:

### Save State

```bash
s
```

```go
func SaveWorld(path string)
```

---

### Load State

```go
func LoadWorld(path string)
```

---

### Infinite Mode

Hash-based sparse universe:

```go
map[Point]struct{}
```

Useful for huge patterns.

---

### Benchmark Targets

```bash
go test -bench .
```

Benchmarks:

```go
BenchmarkStep128x128
BenchmarkStep512x512
BenchmarkStep1024x1024
```

---

# Minimal Dependencies

Only one runtime dependency:

```bash
go get github.com/gdamore/tcell/v2
```

Everything else can be standard library.

That gives you:

* Mouse support
* Keyboard support
* Terminal resizing
* Cross-platform Linux/macOS/Windows
* Very low memory usage
* Smooth interactive editing
* Clean separation between simulation and rendering
* Easy future additions like RLE import/export, infinite worlds, and multithreaded stepping.
