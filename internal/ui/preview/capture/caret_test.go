package capture

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type caretRecorder struct {
	focused bool
	blinks  int
	gen     int
}

func (r *caretRecorder) CaretGen() int { return r.gen }

func (r *caretRecorder) Focused() bool { return r.focused }

func (r *caretRecorder) BlinkCaret() { r.blinks++ }

func TestRouteCaretOnlyRearmsWhileFocused(t *testing.T) {
	focused := &caretRecorder{focused: true}
	cmd, ok := RouteCaret(focused, CaretMsg{})
	if !ok || focused.blinks != 1 {
		t.Fatalf("focused caret: handled=%v blinks=%d", ok, focused.blinks)
	}
	if cmd == nil {
		t.Fatal("a focused blink did not re-arm the timer")
	}

	idle := &caretRecorder{}
	cmd, ok = RouteCaret(idle, CaretMsg{})
	if !ok || idle.blinks != 0 {
		t.Fatalf("unfocused caret: handled=%v blinks=%d", ok, idle.blinks)
	}
	if cmd != nil {
		t.Fatal("an unfocused blink kept the timer running")
	}
}

func TestRouteCaretIgnoresOtherMessages(t *testing.T) {
	root := &caretRecorder{focused: true}
	if cmd, ok := RouteCaret(root, TickMsg{}); ok || cmd != nil {
		t.Fatalf("a capture tick was routed to the caret: handled=%v cmd=%v", ok, cmd)
	}
	if root.blinks != 0 {
		t.Fatalf("an unrelated message blinked the caret %d times", root.blinks)
	}
	if _, ok := RouteCaret(root, tea.KeyMsg{Type: tea.KeyEnter}); ok {
		t.Fatal("a key was claimed by the caret route")
	}
}

// A timer an older focus started stops at its next blink: only the newest
// generation toggles the caret.
func TestRouteCaretDropsAnOlderTimer(t *testing.T) {
	root := &caretRecorder{focused: true, gen: 2}
	cmd, ok := RouteCaret(root, CaretMsg{Gen: 1})
	if !ok || cmd != nil || root.blinks != 0 {
		t.Fatalf("stale blink: handled=%v rearmed=%v blinks=%d", ok, cmd != nil, root.blinks)
	}
	if cmd, _ := RouteCaret(root, CaretMsg{Gen: 2}); cmd == nil || root.blinks != 1 {
		t.Fatalf("current blink: rearmed=%v blinks=%d", cmd != nil, root.blinks)
	}
}
