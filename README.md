# golife

A professional-quality, interactive Conway's Game of Life in terminal written in Go.

## Features

- **Clean Architecture**: Separates simulation, rendering, and input layers.
- **Bit-packed Simulation**: Grid is packed into `uint64` slices for near-zero memory allocation and cache-friendly execution.
- **Multithreaded Stepping**: Parallelizes row computation across CPU cores.
- **TUI Renderer**: Uses `tcell` for fast, cross-platform terminal rendering.
- **Interactive Mouse Support**:
  - **Left Click / Drag**: Draw alive cells.
  - **Right Click / Drag**: Erase cells.
  - **Scroll Wheel**: Zoom in/out.
- **Flexible Keyboard Controls**: Panning, speed control, preset loading, randomized seeding, and manual step-through.

---

## Keyboard Controls

| Key | Action |
|-----|--------|
| `SPACE` | Start / Pause Simulation |
| `N` | Single Step (when paused) |
| `C` | Clear Grid |
| `R` | Randomize Grid |
| `G` | Load Glider (centered) |
| `P` | Load Pulsar (centered) |
| `W` / `A` / `S` / `D` | Pan Viewport (Up / Left / Down / Right) |
| `+` / `-` | Speed Up / Slow Down Simulation |
| `H` | Toggle Bottom Statusbar |
| `T` | Toggle Grid Dots (`·`) |
| `ESC` | Quit |

---

## Build and Run Instructions

### Prerequisites

- Go 1.22+ installed and configured.
- [just](https://github.com/casey/just) command runner installed.

### Commands

To compile the binary:
```bash
just build
```

To run the application with default settings:
```bash
just run
```

To run tests:
```bash
just test
```

To run simulation benchmarks:
```bash
just bench
```

To run with options (e.g. randomized wrapped grid):
```bash
just run-random
```


---

## CLI Flags

- `--width`: Grid width (default: `200`)
- `--height`: Grid height (default: `100`)
- `--fps`: Initial frame/tick rate (default: `10`)
- `--random`: Seeding with randomized noise on launch (default: `false`)
- `--wrap`: Wrap grid boundaries (toroidal universe) (default: `false`)
- `--pattern`: Preset name (`glider`, `pulsar`, `gun`) or path to a custom RLE file to load on start.

### Examples

1. **Toroidal universe with randomized noise**:
   ```bash
   ./bin/golife --random --wrap
   ```

2. **Load Gosper's Glider Gun**:
   ```bash
   ./bin/golife --pattern gun
   ```

3. **Load a custom RLE pattern file**:
   ```bash
   ./bin/golife --pattern assets/patterns/pulsar.life
   ```
