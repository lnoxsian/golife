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
