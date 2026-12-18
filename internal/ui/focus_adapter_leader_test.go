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
	foreground := m.gens.foreground
	var visited []string
	for range 4 {
		pressLeader(t, m, digit('w'))
		sess, _ := m.selected()
		visited = append(visited, sess.Name)
		if m.focused() || m.gens.foreground != foreground {
			t.Fatalf("w opened %q; it should only select it", sess.Name)
		}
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
