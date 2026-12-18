package capture

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// CaretMsg is one blink of the timer started as generation Gen. Opening a
// session starts a new generation, and an older timer's blink is dropped, so
// moving focus from one session to another never leaves two timers toggling
// the same caret.
type CaretMsg struct{ Gen int }

// CaretInterval is the caret's half period, matching the rate most terminals
// blink their own.
const CaretInterval = 530 * time.Millisecond

// CaretTick re-arms the caret timer of generation gen.
func CaretTick(gen int) tea.Cmd {
	return tea.Tick(CaretInterval, func(time.Time) tea.Msg { return CaretMsg{Gen: gen} })
}

type CaretRoot interface {
	Focused() bool
	BlinkCaret()
	// CaretGen is the generation of the timer that may blink the caret.
	CaretGen() int
}

// RouteCaret applies a caret blink, reporting whether msg was one. The timer
// runs only while a session is focused; every other mode lets it die.
func RouteCaret(root CaretRoot, msg tea.Msg) (tea.Cmd, bool) {
	caret, ok := msg.(CaretMsg)
	if !ok {
		return nil, false
	}
	if !root.Focused() || caret.Gen != root.CaretGen() {
		return nil, true
	}
	root.BlinkCaret()
	return CaretTick(caret.Gen), true
}
