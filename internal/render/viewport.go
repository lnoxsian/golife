package render

// PanLeft moves the viewport window to the left.
func (r *Renderer) PanLeft() {
	r.OffsetX += 2
}

// PanRight moves the viewport window to the right.
func (r *Renderer) PanRight() {
	r.OffsetX -= 2
}

// PanUp moves the viewport window up.
func (r *Renderer) PanUp() {
	r.OffsetY += 1
}

// PanDown moves the viewport window down.
func (r *Renderer) PanDown() {
	r.OffsetY -= 1
}

// Center positions the viewport so the world is centered on the screen.
func (r *Renderer) Center(worldWidth, worldHeight int) {
	screenWidth, screenHeight := r.Screen.Size()
	gridHeight := screenHeight - 1 // Avoid overlapping the status bar
	r.OffsetX = (screenWidth - worldWidth*r.Zoom) / 2
	r.OffsetY = (gridHeight - worldHeight*r.Zoom) / 2
}
