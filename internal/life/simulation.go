package life

import (
	"runtime"
	"sync"
)

// Step advances the simulation by one generation.
// It automatically detects the number of CPU cores and runs StepParallel.
func (w *World) Step() {
	w.StepParallel(runtime.NumCPU())
}

// StepParallel advances the simulation by one generation using the specified number of worker goroutines.
func (w *World) StepParallel(workers int) {
	if workers <= 1 {
		w.StepSequential()
		return
	}

	w.ClearNext()

	var wg sync.WaitGroup
	rowsPerWorker := w.Height / workers
	if rowsPerWorker == 0 {
		rowsPerWorker = 1
	}

	for i := 0; i < workers; i++ {
		startY := i * rowsPerWorker
		endY := (i + 1) * rowsPerWorker
		if i == workers-1 {
			endY = w.Height
		}
		if startY >= w.Height {
			break
		}

		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			for y := startY; y < endY; y++ {
				for x := 0; x < w.Width; x++ {
					alive := w.Alive(x, y)
					neighbors := CountNeighbors(w, x, y)
					next := NextState(alive, neighbors)
					w.SetNext(x, y, next)
				}
			}
		}(startY, endY)
	}

	wg.Wait()
	w.SwapBuffers()
}

// StepSequential advances the simulation sequentially in a single thread.
func (w *World) StepSequential() {
	w.ClearNext()
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			alive := w.Alive(x, y)
			neighbors := CountNeighbors(w, x, y)
			next := NextState(alive, neighbors)
			w.SetNext(x, y, next)
		}
	}
	w.SwapBuffers()
}
