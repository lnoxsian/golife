package render

import (
	"github.com/gdamore/tcell/v2"
)

type Renderer struct {
	Screen       tcell.Screen
	OffsetX      int
	OffsetY      int
	Zoom         int
	ShowStatus   bool
	ShowGridDots bool
}

// NewRenderer creates a new Renderer instance.
func NewRenderer() (*Renderer, error) {
	s, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	return &Renderer{
		Screen:       s,
		OffsetX:      0,
		OffsetY:      0,
		Zoom:         1,
		ShowStatus:   true,
		ShowGridDots: true,
	}, nil
}

// Init initializes the tcell screen.
func (r *Renderer) Init() error {
	if err := r.Screen.Init(); err != nil {
		return err
	}
	r.Screen.SetStyle(tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite))
	r.Screen.Clear()
	return nil
}

// Close closes the tcell screen.
func (r *Renderer) Close() {
	r.Screen.Fini()
}

// Show updates the physical screen.
func (r *Renderer) Show() {
	r.Screen.Show()
}
