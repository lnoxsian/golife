package life

// CountNeighbors counts the live neighbors of a cell at (x, y).
func CountNeighbors(world *World, x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			if world.Alive(x+dx, y+dy) {
				count++
			}
		}
	}
	return count
}

// NextState applies Conway's rules to a cell given its current status and neighbor count.
func NextState(alive bool, neighbors int) bool {
	if alive {
		return neighbors == 2 || neighbors == 3
	}
	return neighbors == 3
}
