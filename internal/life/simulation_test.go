package life

import (
	"testing"
)

func TestNewWorld(t *testing.T) {
	w := NewWorld(10, 10)
	if w.Width != 10 || w.Height != 10 {
		t.Errorf("Expected width/height 10, got %d/%d", w.Width, w.Height)
	}
}

func TestToggleAndAlive(t *testing.T) {
	w := NewWorld(10, 10)
	if w.Alive(2, 3) {
		t.Error("New world should have all dead cells")
	}
	w.Toggle(2, 3)
	if !w.Alive(2, 3) {
		t.Error("Cell should be alive after toggle")
	}
	w.Toggle(2, 3)
	if w.Alive(2, 3) {
		t.Error("Cell should be dead after second toggle")
	}
}

func TestStepGlider(t *testing.T) {
	w := NewWorld(10, 10)
	LoadGlider(w, 1, 1)

	// A glider should move diagonally. After 4 steps, it repeats its shape shifted by (1,1).
	for i := 0; i < 4; i++ {
		w.Step()
	}

	pop := w.Population()
	if pop != 5 {
		t.Errorf("Expected glider population to remain 5, got %d", pop)
	}
}

func TestWorldResize(t *testing.T) {
	w := NewWorld(10, 10)
	w.Set(2, 3, true)
	w.Set(5, 5, true)

	// Resize larger
	w.Resize(20, 20)
	if w.Width != 20 || w.Height != 20 {
		t.Errorf("Expected size 20x20, got %dx%d", w.Width, w.Height)
	}
	if !w.Alive(2, 3) || !w.Alive(5, 5) {
		t.Error("Existing cells should remain alive after growing size")
	}

	// Resize smaller
	w.Resize(4, 4)
	if w.Width != 4 || w.Height != 4 {
		t.Errorf("Expected size 4x4, got %dx%d", w.Width, w.Height)
	}
	if !w.Alive(2, 3) {
		t.Error("Cells within new boundaries should remain alive")
	}
	if w.Alive(5, 5) {
		t.Error("Cells outside new boundaries should be discarded")
	}
}

func TestWorldWrap(t *testing.T) {
	// Wrap = false
	w := NewWorld(10, 10)
	w.Wrap = false
	w.Set(10, 0, true)
	if w.Alive(10, 0) {
		t.Error("Expected cell at (10, 0) to be dead/out of bounds when Wrap is false")
	}
	if w.Alive(0, 0) {
		t.Error("Expected cell at (0, 0) to be dead when setting out of bounds")
	}

	// Wrap = true
	w.Wrap = true
	w.Set(10, 0, true) // Should wrap to (0, 0)
	if !w.Alive(0, 0) {
		t.Error("Expected cell to wrap to (0, 0)")
	}
	if !w.Alive(10, 0) {
		t.Error("Alive check at (10, 0) should wrap and report alive")
	}

	w.Set(-1, -1, true) // Should wrap to (9, 9)
	if !w.Alive(9, 9) {
		t.Error("Expected negative coordinate cell to wrap to (9, 9)")
	}

	w.Toggle(10, 10) // Wraps to (0, 0) -> should toggle (0, 0) to false
	if w.Alive(0, 0) {
		t.Error("Expected Toggle to wrap and set (0, 0) to false")
	}
}



func BenchmarkStep128x128(b *testing.B) {
	w := NewWorld(128, 128)
	w.Randomize()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Step()
	}
}

func BenchmarkStep512x512(b *testing.B) {
	w := NewWorld(512, 512)
	w.Randomize()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Step()
	}
}

func BenchmarkStep1024x1024(b *testing.B) {
	w := NewWorld(1024, 1024)
	w.Randomize()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Step()
	}
}
