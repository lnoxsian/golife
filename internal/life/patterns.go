package life

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// LoadGlider loads a glider pattern at coordinates (x, y).
func LoadGlider(w *World, x, y int) {
	w.Set(x+1, y, true)
	w.Set(x+2, y+1, true)
	w.Set(x, y+2, true)
	w.Set(x+1, y+2, true)
	w.Set(x+2, y+2, true)
}

// LoadPulsar loads a pulsar pattern centered at (x, y).
func LoadPulsar(w *World, x, y int) {
	offsets := []struct{ dx, dy int }{
		{2, 1}, {3, 1}, {4, 1}, {8, 1}, {9, 1}, {10, 1},
		{2, 6}, {3, 6}, {4, 6}, {8, 6}, {9, 6}, {10, 6},
		{2, 8}, {3, 8}, {4, 8}, {8, 8}, {9, 8}, {10, 8},
		{2, 13}, {3, 13}, {4, 13}, {8, 13}, {9, 13}, {10, 13},
		{1, 2}, {1, 3}, {1, 4}, {1, 8}, {1, 9}, {1, 10},
		{6, 2}, {6, 3}, {6, 4}, {6, 8}, {6, 9}, {6, 10},
		{8, 2}, {8, 3}, {8, 4}, {8, 8}, {8, 9}, {8, 10},
		{13, 2}, {13, 3}, {13, 4}, {13, 8}, {13, 9}, {13, 10},
	}
	for _, o := range offsets {
		w.Set(x-7+o.dx, y-7+o.dy, true)
	}
}

// LoadGun loads Gosper's Glider Gun at (x, y).
func LoadGun(w *World, x, y int) {
	dots := []struct{ dx, dy int }{
		{1, 5}, {2, 5}, {1, 6}, {2, 6},
		{11, 5}, {11, 6}, {11, 7},
		{12, 4}, {12, 8},
		{13, 3}, {13, 9},
		{14, 3}, {14, 9},
		{15, 6},
		{16, 4}, {16, 8},
		{17, 5}, {17, 6}, {17, 7},
		{18, 6},
		{21, 3}, {21, 4}, {21, 5},
		{22, 3}, {22, 4}, {22, 5},
		{23, 2}, {23, 6},
		{25, 1}, {25, 2}, {25, 6}, {25, 7},
		{35, 3}, {35, 4}, {36, 3}, {36, 4},
	}
	for _, d := range dots {
		w.Set(x+d.dx, y+d.dy, true)
	}
}

// LoadRLE loads an RLE file into the world at the specified coordinates.
func LoadRLE(w *World, path string, startX, startY int) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var rleBuilder strings.Builder
	headerFound := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if !headerFound && strings.Contains(line, "x") && strings.Contains(line, "y") {
			headerFound = true
			continue
		}
		rleBuilder.WriteString(line)
		if strings.Contains(line, "!") {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	rleData := rleBuilder.String()
	x := startX
	y := startY
	countStr := ""

	for i := 0; i < len(rleData); i++ {
		char := rleData[i]
		if char >= '0' && char <= '9' {
			countStr += string(char)
			continue
		}

		count := 1
		if countStr != "" {
			c, err := strconv.Atoi(countStr)
			if err == nil {
				count = c
			}
			countStr = ""
		}

		switch char {
		case 'b':
			x += count
		case 'o':
			for j := 0; j < count; j++ {
				w.Set(x, y, true)
				x++
			}
		case '$':
			y += count
			x = startX
		case '!':
			return nil
		}
	}

	return nil
}

// LoadPatternByName loads a preset pattern by name.
func LoadPatternByName(w *World, patternName string, x, y int) bool {
	switch strings.ToLower(patternName) {
	case "glider":
		LoadGlider(w, x, y)
		return true
	case "pulsar":
		LoadPulsar(w, x, y)
		return true
	case "gun", "gosper":
		LoadGun(w, x, y)
		return true
	}
	return false
}
