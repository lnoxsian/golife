package input

import (
	"github.com/gdamore/tcell/v2"
)

// AppController defines the interface that the main application must satisfy
// to receive commands from keyboard inputs.
type AppController interface {
	ToggleRunning()
	StepSingle()
	Clear()
	Randomize()
	LoadPreset(name string)
	SpeedUp()
	SpeedDown()
	PanLeft()
	PanRight()
	PanUp()
	PanDown()
	ToggleStatus()
	ToggleGridDots()
	Quit()
}

// HandleKey maps keyboard events to AppController actions.
func HandleKey(ctrl AppController, event *tcell.EventKey) {
	switch event.Key() {
	case tcell.KeyRune:
		switch event.Rune() {
		case ' ':
			ctrl.ToggleRunning()
		case 'n', 'N':
			ctrl.StepSingle()
		case 'c', 'C':
			ctrl.Clear()
		case 'r', 'R':
			ctrl.Randomize()
		case 'g', 'G':
			ctrl.LoadPreset("glider")
		case 'p', 'P':
			ctrl.LoadPreset("pulsar")
		case '+':
			ctrl.SpeedUp()
		case '-':
			ctrl.SpeedDown()
		case 'w', 'W':
			ctrl.PanUp()
		case 'a', 'A':
			ctrl.PanLeft()
		case 's', 'S':
			ctrl.PanDown()
		case 'd', 'D':
			ctrl.PanRight()
		case 'h', 'H':
			ctrl.ToggleStatus()
		case 't', 'T':
			ctrl.ToggleGridDots()
		}
	case tcell.KeyEscape:
		ctrl.Quit()
	}
}
