package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/lnoxsian/golife/internal/app"
)

func main() {
	width := flag.Int("width", 200, "world width")
	height := flag.Int("height", 100, "world height")
	fps := flag.Int("fps", 10, "frames per second")
	random := flag.Bool("random", false, "randomize initial world state")
	pattern := flag.String("pattern", "", "preset pattern (glider, pulsar, gun) or path to RLE file")
	wrap := flag.Bool("wrap", false, "wrap around boundaries (toroidal world)")

	flag.Parse()

	autoScale := true
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "width" || f.Name == "height" {
			autoScale = false
		}
	})

	if !autoScale && (*width <= 0 || *height <= 0) {
		fmt.Fprintf(os.Stderr, "Error: width and height must be positive values\n")
		os.Exit(1)
	}

	cfg := app.Config{
		Width:     *width,
		Height:    *height,
		FPS:       *fps,
		Random:    *random,
		Pattern:   *pattern,
		Wrap:      *wrap,
		AutoScale: autoScale,
	}

	application, err := app.NewApp(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing application: %v\n", err)
		os.Exit(1)
	}

	if err := application.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running application: %v\n", err)
		os.Exit(1)
	}
}
