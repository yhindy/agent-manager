package ui

import (
	"fmt"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uifocus "github.com/YoanWai/agent-manager/internal/ui/focus"
	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
	uiquick "github.com/YoanWai/agent-manager/internal/ui/quick"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	tea "github.com/charmbracelet/bubbletea"
)

// leaderHint is the status bar while the leader waits for its second key.
const leaderHint = "leader: 1-9 selects that agent · w the next one waiting on you · n/p next/previous · u your requests · k the command palette · again sends the key"

// leaderKey runs the leader and the key after it, on the list and in a
// focused session alike: 1-9 selects that agent, w the next agent waiting on
// the user, and the leader again reaches a focused agent as itself. Any
// other key after the leader is dropped on the list, as tmux drops a key
// its prefix table does not hold; in a focused session it reaches the
// agent with the leader before it. It reports false for every key it leaves alone.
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
			return m.forwardAfterLeader(msg), true
		}
		if m.quickBarOnTop() {
			cmd, _ := m.surfaceKey(msg)
			return cmd, true
		}
		return nil, true
	case msg.Type == tea.KeyRunes && !msg.Paste && len(msg.Runes) > 0 && msg.Runes[0] >= '1' && msg.Runes[0] <= '9':
		return m.jumpToNumber(int(msg.Runes[0] - '0')), true
	case name == "w" || name == "tab":
		return m.jumpToWaiting(), true
	case name == "n":
		return m.stepAgent(1), true
	case name == "p":
		return m.stepAgent(-1), true
	case name == "u" && !m.quickBarOnTop():
		return m.openRequests(), true
	case name == "k":
		return m.openPalette(), true
	case m.focused():
		// A key the leader has no use for reaches the agent with the
		// leader before it, rather than vanishing: a terminal that sends
		// the leader for a key of its own (iTerm's cmd+← sends ctrl+a, the
		// shell's start of line) would otherwise eat the key after it.
		sendLeader := m.forwardAfterLeader(m.leaderPress())
		sendKey := m.forwardAfterLeader(msg)
		return tea.Sequence(sendLeader, sendKey), true
	case m.quickBarOnTop():
		// The prompt bar edits text: the leader and the key both reach it,
		// as they would with no leader set.
		sendLeader, _ := m.surfaceKey(m.leaderPress())
		sendKey, _ := m.surfaceKey(msg)
		return tea.Sequence(sendLeader, sendKey), true
	}
	return nil, true
}

// forwardAfterLeader sends a key to the focused agent and redraws: a
// forwarded key keeps the frame as drawn, which still shows leaderHint.
func (m *Model) forwardAfterLeader(msg tea.KeyMsg) tea.Cmd {
	_, cmd := m.handleFocusKey(msg)
	m.layout.keepFrame = false
	return cmd
}

// quickBarOnTop is whether the docked prompt bar is the surface on top.
func (m *Model) quickBarOnTop() bool {
	top, onSurface := m.top()
	if !onSurface {
		return false
	}
	_, bar := top.(*uiquick.Surface)
	return bar
}

// leaderPress is the leader as the key the terminal sends for it.
func (m *Model) leaderPress() tea.KeyMsg {
	keys := m.services.keys.Binding(keybind.Leader).Keys()
	if len(keys) == 0 {
		return tea.KeyMsg{}
	}
	press, _ := uiframe.LegendKey(keys[0].Tea())
	return press
}

// leaderReachable is whether the manager reads the leader now: on the list
// in browse mode, in a focused session with no card over it, or in the
// docked prompt bar. A dialog,
// the review, or the list's search keeps every key it is given.
func (m *Model) leaderReachable() bool {
	if m.base != baseList {
		return false
	}
	top, onSurface := m.top()
	if !onSurface {
		return !m.rail.Busy()
	}
	switch top.(type) {
	case *uifocus.Surface, *uiquick.Surface:
		return true
	}
	return false
}

func (m *Model) jumpToNumber(n int) tea.Cmd {
	id, ok := m.rail.NthAgent(n)
	if !ok {
		m.reportWarn(fmt.Sprintf("no agent %d in the list", n))
		return nil
	}
	return m.selectAgent(id)
}

// jumpToWaiting selects the next agent after the selected one that waits on
// the user, wrapping, the way 1-9 select theirs, so pressing it again walks
// every such agent in turn.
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
	return m.selectAgent(id)
}

// stepAgent selects the agent delta places from the selected one, wrapping,
// as tmux's prefix n and p step through windows.
func (m *Model) stepAgent(delta int) tea.Cmd {
	from := ""
	if sess, ok := m.selected(); ok {
		from = sess.ID
	}
	id, ok := m.rail.StepAgent(from, delta)
	if !ok {
		m.reportWarn("no agents in the list")
		return nil
	}
	return m.selectAgent(id)
}

// selectAgent puts the list's cursor on the agent without opening it: a
// focused session is left for the list, the preview shows the agent, and
// the open key goes in when the user wants it.
func (m *Model) selectAgent(id string) tea.Cmd {
	var leave tea.Cmd
	if m.focused() {
		leave = m.leaveFocus()
	}
	decision, ok := m.rail.Reveal(id)
	if !ok {
		m.reportErr("that agent is not in the list")
		return leave
	}
	m.gens.foreground++
	_, cmd := m.applyRailDecision(decision)
	if m.quickBarOnTop() {
		// The bar keeps its draft and now answers this agent.
		cmd = tea.Batch(cmd, m.quickWorktreeProbeCmd(false))
	}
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

// attachNumber is the leader's 1-9 from an attached session: the session
// is left and the list selects the agent it names, as on the list.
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
// left and the list selects the next agent waiting on the user.
func (m *Model) attachWaiting(from string) tea.Cmd {
	id, ok := m.rail.NextAttention(from)
	if !ok {
		m.focusSession(from)
		m.reportDone("no other agent is waiting on you")
		m.requestRefresh()
		return nil
	}
	return m.attachRevealed(id)
}

// attachStep is the leader's n and p from an attached session.
func (m *Model) attachStep(from string, delta int) tea.Cmd {
	id, ok := m.rail.StepAgent(from, delta)
	if !ok {
		m.reportWarn("no agents in the list")
		m.requestRefresh()
		return nil
	}
	return m.attachRevealed(id)
}

// attachRevealed selects the agent on the list a leader key from an
// attached session asked for; the session it came from is already left.
func (m *Model) attachRevealed(id string) tea.Cmd {
	decision, ok := m.rail.Reveal(id)
	if !ok {
		m.reportErr("that agent is not in the list")
		m.requestRefresh()
		return nil
	}
	m.gens.foreground++
	_, cmd := m.applyRailDecision(decision)
	m.requestRefresh()
	return cmd
}
