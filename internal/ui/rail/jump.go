package rail

// JumpSlots is how many listed agents the leader key reaches by number.
const JumpSlots = 9

// JumpAgents is the local agents in the order the list draws them, folded
// groups included, so a number keeps its agent whether its group is open
// or not. Shells are left out: the numbers are for agents.
func (m Model) JumpAgents() []Session {
	var agents []Session
	for _, session := range m.listedSessions() {
		if !session.IsShell {
			agents = append(agents, session)
		}
	}
	return agents
}

// JumpSlot maps each of the first JumpSlots agents to its number, from 1.
func (m Model) JumpSlot() map[string]int {
	slots := map[string]int{}
	for i, session := range m.JumpAgents() {
		if i >= JumpSlots {
			break
		}
		slots[session.ID] = i + 1
	}
	return slots
}

// NthAgent is the agent the leader then n reaches, counted from 1.
func (m Model) NthAgent(n int) (string, bool) {
	agents := m.JumpAgents()
	if n < 1 || n > len(agents) || n > JumpSlots {
		return "", false
	}
	return agents[n-1].ID, true
}

// StepAgent is the agent delta places from the one named in list order,
// wrapping; from the first or last when the one named is not an agent.
func (m Model) StepAgent(from string, delta int) (string, bool) {
	agents := m.JumpAgents()
	if len(agents) == 0 {
		return "", false
	}
	at := -1
	for i, session := range agents {
		if session.ID == from {
			at = i
			break
		}
	}
	if at < 0 {
		if delta > 0 {
			return agents[0].ID, true
		}
		return agents[len(agents)-1].ID, true
	}
	n := len(agents)
	return agents[((at+delta)%n+n)%n].ID, true
}

// NextAttention is the first agent after the one named that waits on the
// user (waiting, finished or errored), in list order and wrapping around.
// The agent named is only chosen when it is the one left.
func (m Model) NextAttention(after string) (string, bool) {
	agents := m.JumpAgents()
	start := -1
	for i, session := range agents {
		if session.ID == after {
			start = i
			break
		}
	}
	for step := 1; step <= len(agents); step++ {
		session := agents[(start+step+len(agents))%len(agents)]
		if session.ID != after && attentionStatus(session.Status) {
			return session.ID, true
		}
	}
	return "", false
}

// Reveal puts the cursor on a local session, opening the groups that fold
// it away. The decision carries the move, so the preview follows, and the
// folds to save when a group had to open.
func (m *Model) Reveal(id string) (Decision, bool) {
	previous, previousOK := m.Selected()
	var group string
	for _, session := range m.snapshot.Sessions {
		if session.ID == id {
			group = session.Group
			break
		}
	}
	opened := false
	for path := group; path != ""; path = ParentGroup(path) {
		if m.folded("", path) {
			m.setFolded("", path, false)
			opened = true
		}
	}
	if opened {
		m.rebuildRows()
	}
	if !m.FocusSession(id) {
		return Decision{Consumed: true}, false
	}
	current, _ := m.Selected()
	decision := Decision{Consumed: true, Selection: current, SelectionChanged: !previousOK || previous != current}
	if decision.SelectionChanged {
		decision.SelectionEffect = SelectionEffectPreview
	}
	if opened {
		decision.Mutations = []Mutation{m.saveFolds()}
	}
	return decision, true
}

// WithIntent is the decision with an action to run on its selection.
func (d Decision) WithIntent(kind ActionKind) Decision {
	d.Intent = Intent{Kind: kind, Target: d.Selection}
	return d
}

// numberedSlots is the numbers the list draws: none while the leader is
// unbound or in the archived view, where no number reaches a row.
func (m Model) numberedSlots(ctx RenderContext) map[string]int {
	if !ctx.Numbered || m.showArchived {
		return nil
	}
	return m.JumpSlot()
}
