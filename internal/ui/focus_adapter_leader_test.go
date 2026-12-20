package ui

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	tea "github.com/charmbracelet/bubbletea"
)

func pressLeader(t *testing.T, m *Model, then tea.KeyMsg) {
	t.Helper()
	if _, ok := m.leaderKey(tea.KeyMsg{Type: tea.KeyCtrlB}); !ok {
		t.Fatal("the leader was not taken")
	}
	if !m.focus.leaderArmed || !strings.Contains(m.errBar.text, "1-9") {
		t.Fatalf("armed=%v bar=%q, want the leader hint", m.focus.leaderArmed, m.errBar.text)
	}
	if _, ok := m.leaderKey(then); !ok {
		t.Fatalf("the key after the leader (%s) was not taken", then)
	}
	if m.focus.leaderArmed {
		t.Fatal("the leader stayed armed after its second key")
	}
}

func digit(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func TestLeaderDigitSelectsThatAgentOfTheList(t *testing.T) {
	m := shotModel()
	pressLeader(t, m, digit('3'))
	if sess, _ := m.selected(); sess.Name != "auth-refresh" {
		t.Fatalf("selected %q, want the third agent auth-refresh", sess.Name)
	}
	pressLeader(t, m, digit('9'))
	if !strings.Contains(m.errBar.text, "no agent 9") {
		t.Fatalf("bar %q, want a missing-agent warning", m.errBar.text)
	}
}

func TestLeaderWCyclesAgentsWaitingOnTheUser(t *testing.T) {
	m := shotModel()
	var visited []string
	for range 4 {
		pressLeader(t, m, digit('w'))
		sess, _ := m.selected()
		visited = append(visited, sess.Name)
	}
	want := []string{"flaky-e2e", "db-migrations", "auth-refresh", "flaky-e2e"}
	if strings.Join(visited, " ") != strings.Join(want, " ") {
		t.Fatalf("visited %v, want %v", visited, want)
	}
}

func TestLeaderLeavesOtherKeysAndIsOffWhenUnbound(t *testing.T) {
	m := shotModel()
	if _, ok := m.leaderKey(digit('3')); ok {
		t.Fatal("a digit without the leader was taken")
	}
	pressLeader(t, m, digit('x'))
	if sess, _ := m.selected(); sess.Name != "add-rate-limiting" {
		t.Fatalf("an unknown key after the leader moved the cursor to %q", sess.Name)
	}
	m.services.keys = m.services.keys.With(keybind.Leader, keybind.Binding{})
	if _, ok := m.leaderKey(tea.KeyMsg{Type: tea.KeyCtrlB}); ok {
		t.Fatal("ctrl+b was taken with the leader unbound")
	}
}

func TestLeaderNAndPStepThroughAgentsLikeTmuxWindows(t *testing.T) {
	m := shotModel()
	agents := m.rail.JumpAgents()
	pressLeader(t, m, digit('1'))
	var visited, want []string
	for i, k := range "nnpppp" {
		pressLeader(t, m, digit(k))
		sess, _ := m.selected()
		visited = append(visited, sess.ID)
		at := []int{1, 2, 1, 0, -1, -2}[i]
		want = append(want, agents[(at+len(agents))%len(agents)].ID)
	}
	if strings.Join(visited, " ") != strings.Join(want, " ") {
		t.Fatalf("n n p p p p from agent 1 visited %v, want %v (wrapping past the first)", visited, want)
	}
}

// The leader's keys only select: from a focused agent they leave it for
// the list, and the open key goes in when the user wants it.
func TestLeaderKeysSelectWithoutOpening(t *testing.T) {
	m := buildModel(t)
	createSession(t, m, "alpha", t.TempDir(), "")
	createSession(t, m, "beta", t.TempDir(), "")
	for _, k := range "2np" {
		m.selectSessionRow(t, "alpha")
		updated, _ := m.focusSelected()
		m = updated.(*Model)
		m.drainEffects(t)
		if !m.focused() {
			t.Fatal("test setup: alpha is not focused")
		}
		m.leaderKey(tea.KeyMsg{Type: tea.KeyCtrlB})
		m.leaderKey(digit(k))
		m.drainEffects(t)
		if m.focused() {
			t.Fatalf("leader %c focused an agent; it should only select", k)
		}
	}
}

// In the docked prompt bar the leader moves the bar to another agent and
// keeps the draft; a key it has no use for is typed as usual.
func TestLeaderSelectsAnAgentFromThePromptBar(t *testing.T) {
	m := buildModel(t)
	createSession(t, m, "alpha", t.TempDir(), "")
	createSession(t, m, "beta", t.TempDir(), "")
	m.selectSessionRow(t, "alpha")
	m.openQuickMode()
	if m.quick() == nil {
		t.Fatalf("quick mode should activate, err = %q", m.errBar.text)
	}
	m.quick().Input.SetValue("draft")

	m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlB})
	m.handleKey(digit('n'))
	m.drainEffects(t)
	if sess, ok := m.selected(); !ok || sess.Name != "beta" {
		t.Fatalf("leader n from the bar selected %+v, want beta", sess.Name)
	}
	if m.quick() == nil || m.quick().Input.Value() != "draft" {
		t.Fatal("the bar should stay open with its draft")
	}

	m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlB})
	m.handleKey(digit('z'))
	if got := m.quick().Input.Value(); !strings.Contains(got, "z") {
		t.Fatalf("a key the leader has no use for should reach the bar, value = %q", got)
	}
}
