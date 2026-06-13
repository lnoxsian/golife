package life

import (
	"math/rand"
)

type World struct {
	Width   int
	Height  int
	Wrap    bool
	Current []uint64
	Next    []uint64
}

// NewWorld creates a new World.
func NewWorld(w, h int) *World {
	wordsPerRow := (w + 63) / 64
	return &World{
		Width:   w,
		Height:  h,
		Current: make([]uint64, h*wordsPerRow),
		Next:    make([]uint64, h*wordsPerRow),
	}
}

// WordsPerRow returns the number of uint64 words needed per row.
func (w *World) WordsPerRow() int {
	return (w.Width + 63) / 64
}

// Alive checks if cell (x, y) is alive.
func (w *World) Alive(x, y int) bool {
	if w.Wrap {
		x = (x%w.Width + w.Width) % w.Width
		y = (y%w.Height + w.Height) % w.Height
	} else {
		if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
			return false
		}
	}
	wordsPerRow := w.WordsPerRow()
	idx := y*wordsPerRow + x/64
	bit := uint(x % 64)
	return (w.Current[idx] & (1 << bit)) != 0
}

// Set sets the alive status of cell (x, y).
func (w *World) Set(x, y int, alive bool) {
	if w.Wrap {
		x = (x%w.Width + w.Width) % w.Width
		y = (y%w.Height + w.Height) % w.Height
	} else {
		if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
			return
		}
	}
	wordsPerRow := w.WordsPerRow()
	idx := y*wordsPerRow + x/64
	bit := uint(x % 64)
	if alive {
		w.Current[idx] |= (1 << bit)
	} else {
		w.Current[idx] &= ^(1 << bit)
	}
}

// Toggle toggles the alive status of cell (x, y).
func (w *World) Toggle(x, y int) {
	if w.Wrap {
		x = (x%w.Width + w.Width) % w.Width
		y = (y%w.Height + w.Height) % w.Height
	} else {
		if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
			return
		}
	}
	wordsPerRow := w.WordsPerRow()
	idx := y*wordsPerRow + x/64
	bit := uint(x % 64)
	w.Current[idx] ^= (1 << bit)
}

// Clear clears the world.
func (w *World) Clear() {
	for i := range w.Current {
		w.Current[i] = 0
		w.Next[i] = 0
	}
}

// Randomize randomizes the cell states in the world.
func (w *World) Randomize() {
	for i := range w.Current {
		w.Current[i] = rand.Uint64()
	}
	w.maskExtraBits(w.Current)
}

// maskExtraBits clears bits beyond w.Width in the last word of each row.
func (w *World) maskExtraBits(buf []uint64) {
	wordsPerRow := w.WordsPerRow()
	extraBits := w.Width % 64
	if extraBits == 0 {
		return
	}
	mask := (uint64(1) << uint(extraBits)) - 1
	for y := 0; y < w.Height; y++ {
		idx := y*wordsPerRow + wordsPerRow - 1
		buf[idx] &= mask
	}
}

// SetNext sets the cell status in the next generation buffer.
func (w *World) SetNext(x, y int, alive bool) {
	if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
		return
	}
	wordsPerRow := w.WordsPerRow()
	idx := y*wordsPerRow + x/64
	bit := uint(x % 64)
	if alive {
		w.Next[idx] |= (1 << bit)
	} else {
		w.Next[idx] &= ^(1 << bit)
	}
}

// ClearNext clears the next generation buffer.
func (w *World) ClearNext() {
	for i := range w.Next {
		w.Next[i] = 0
	}
}

// SwapBuffers swaps current and next generation buffers.
func (w *World) SwapBuffers() {
	w.Current, w.Next = w.Next, w.Current
}

// Resize dynamically adjusts the world grid size, copying existing cells that fit in the new dimensions.
func (w *World) Resize(newW, newH int) {
	if newW == w.Width && newH == w.Height {
		return
	}

	newWordsPerRow := (newW + 63) / 64
	newCurrent := make([]uint64, newH*newWordsPerRow)
	newNext := make([]uint64, newH*newWordsPerRow)

	minW := w.Width
	if newW < minW {
		minW = newW
	}
	minH := w.Height
	if newH < minH {
		minH = newH
	}

	oldWordsPerRow := w.WordsPerRow()

	for y := 0; y < minH; y++ {
		for x := 0; x < minW; x++ {
			oldIdx := y*oldWordsPerRow + x/64
			oldBit := uint(x % 64)
			alive := (w.Current[oldIdx] & (1 << oldBit)) != 0

			if alive {
				newIdx := y*newWordsPerRow + x/64
				newBit := uint(x % 64)
				newCurrent[newIdx] |= (1 << newBit)
			}
		}
	}

	w.Width = newW
	w.Height = newH
	w.Current = newCurrent
	w.Next = newNext
}

// Population counts total number of active/alive cells.
func (w *World) Population() int {
	pop := 0
	for _, val := range w.Current {
		pop += popcount(val)
	}
	return pop
}

func popcount(x uint64) int {
	count := 0
	for x > 0 {
		count += int(x & 1)
		x >>= 1
	}
	return count
}
