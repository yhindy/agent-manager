package ui

import (
	"fmt"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uifocus "github.com/YoanWai/agent-manager/internal/ui/focus"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	tea "github.com/charmbracelet/bubbletea"
)

// leaderHint is the status bar while the leader waits for its second key.
const leaderHint = "leader: 1-9 opens that agent · w the next one waiting on you · again sends the key"

// leaderKey runs the leader and the key after it, on the list and in a
// focused session alike: 1-9 opens that agent, w the next agent waiting on
// the user, and the leader again reaches a focused agent as itself. Any
// other key after the leader is dropped, as tmux drops a key its prefix
// table does not hold. It reports false for every key it leaves alone.
func (m *Model) leaderKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if !m.leaderReachable() {
		m.focus.leaderArmed = false
		return nil, false
	}
	leader := m.services.keys.Binding(keybind.Leader)
	name := keybind.Normalize(msg.String())
	if !m.focus.leaderArmed {
		if msg.Paste || !leader.Has(name) {
			return nil, false
		}
		m.focus.leaderArmed = true
		m.reportDone(leaderHint)
		return nil, true
	}
	m.focus.leaderArmed = false
	if m.errBar.done == leaderHint {
		m.clearErr()
	}
	switch {
	case leader.Has(name):
		if m.focused() {
			_, cmd := m.handleFocusKey(msg)
			return cmd, true
		}
		return nil, true
	case msg.Type == tea.KeyRunes && !msg.Paste && len(msg.Runes) > 0 && msg.Runes[0] >= '1' && msg.Runes[0] <= '9':
		return m.jumpToNumber(int(msg.Runes[0] - '0')), true
	case name == "w" || name == "tab":
		return m.jumpToWaiting(), true
	}
	return nil, true
}

// leaderReachable is whether the manager reads the leader now: on the list
// in browse mode, or in a focused session with no card over it. A dialog,
// the review, or the list's search keeps every key it is given.
func (m *Model) leaderReachable() bool {
	if m.base != baseList {
		return false
	}
	top, onSurface := m.top()
	if !onSurface {
		return !m.rail.Busy()
	}
	_, focused := top.(*uifocus.Surface)
	return focused
}

func (m *Model) jumpToNumber(n int) tea.Cmd {
	id, ok := m.rail.NthAgent(n)
	if !ok {
		m.reportWarn(fmt.Sprintf("no agent %d in the list", n))
		return nil
	}
	return m.jumpTo(id)
}

// jumpToWaiting selects the next agent after the selected one that waits
// on the user, wrapping, so pressing it again walks every such agent in
// turn. It only moves the selection: the preview shows the agent, and the
// open key goes in. A focused session is left for the list.
func (m *Model) jumpToWaiting() tea.Cmd {
	from := ""
	if sess, ok := m.selected(); ok {
		from = sess.ID
	}
	id, ok := m.rail.NextAttention(from)
	if !ok {
		m.reportDone("no other agent is waiting on you")
		return nil
	}
	return m.selectOnly(id)
}

// selectOnly puts the list's cursor on the agent without opening it.
func (m *Model) selectOnly(id string) tea.Cmd {
	var leave tea.Cmd
	if m.focused() {
		leave = m.leaveFocus()
	}
	decision, ok := m.rail.Reveal(id)
	if !ok {
		m.reportErr("that agent is not in the list")
		return leave
	}
	_, cmd := m.applyRailDecision(decision)
	return tea.Batch(leave, cmd)
}

func attentionStatus(state string) bool {
	return state == "waiting" || state == "finished" || state == "errored"
}

// jumpTo selects the agent and opens it the way the open key would: a
// focused session hands focus to it, and the list opens it as Enter does.
func (m *Model) jumpTo(id string) tea.Cmd {
	wasFocused := m.focused()
	if current, ok := m.selected(); ok && current.ID == id && wasFocused {
		return nil
	}
	var leave tea.Cmd
	if wasFocused {
		leave = m.leaveFocus()
	}
	decision, ok := m.rail.Reveal(id)
	if !ok {
		m.reportErr("that agent is not in the list")
		return leave
	}
	kind := uirail.Attach
	if wasFocused || m.enterFocuses() {
		kind = uirail.Focus
	}
	m.gens.foreground++
	_, cmd := m.applyRailDecision(decision.WithIntent(kind))
	return tea.Batch(leave, cmd)
}

// attachNumber is the leader's 1-9 from an attached session: the agent it
// names is attached in turn, so the keys work the same from inside it.
func (m *Model) attachNumber(n int) tea.Cmd {
	id, ok := m.rail.NthAgent(n)
	if !ok {
		m.reportWarn(fmt.Sprintf("no agent %d in the list", n))
		m.requestRefresh()
		return nil
	}
	return m.attachRevealed(id)
}

// attachWaiting is the leader's w from an attached session: the session is
// left, and the list selects the next agent waiting on the user.
func (m *Model) attachWaiting(from string) tea.Cmd {
	m.requestRefresh()
	id, ok := m.rail.NextAttention(from)
	if !ok {
		if decision, found := m.rail.Reveal(from); found {
			m.applyRailDecision(decision)
		}
		m.reportDone("no other agent is waiting on you")
		return nil
	}
	return m.selectOnly(id)
}

func (m *Model) attachRevealed(id string) tea.Cmd {
	decision, ok := m.rail.Reveal(id)
	if !ok {
		m.reportErr("that agent is not in the list")
		m.requestRefresh()
		return nil
	}
	m.gens.foreground++
	_, cmd := m.applyRailDecision(decision.WithIntent(uirail.Attach))
	return cmd
}
