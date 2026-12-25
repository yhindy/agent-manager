package ui

import (
	"github.com/YoanWai/agent-manager/internal/store"
	uidialogs "github.com/YoanWai/agent-manager/internal/ui/dialogs"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestRequestsPanelTracksEachPrompt(t *testing.T) {
	m := buildModel(t)
	m.layout.width, m.layout.height = 112, 30
	createSession(t, m, "network", t.TempDir(), "")
	m.selectSessionRow(t, "network")
	sess, _ := m.selected()
	st := m.services.store
	for _, question := range []string{"Check latency", "Compare yesterday"} {
		if err := st.RecordQuickSendForLaunch(sess, question); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetLastPrompt(sess.ID, "agent to agent"); err != nil {
		t.Fatal(err)
	}
	typeKeys(m, "p")
	m.drainEffects(t)
	s, ok := surfaceOf[*uidialogs.RequestsSurface](m)
	if !ok {
		t.Fatalf("requests did not open: %s", m.errBar.text)
	}
	frame := ansi.Strip(preparedView(m))
	if !strings.Contains(frame, "2 open") || !strings.Contains(frame, "Check latency") || !strings.Contains(frame, "Compare yesterday") || strings.Contains(frame, "agent to agent") {
		t.Fatal(frame)
	}
	s.Click(m, 3)
	if s.Cursor != 1 {
		t.Fatal("click failed")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if !s.Rows[1].Handled || s.Rows[1].Prompt != "Check latency" {
		t.Fatal(s.Rows)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if s.Rows[1].Handled {
		t.Fatal("could not reopen")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.onList() {
		t.Fatal("did not return to list")
	}
}

func TestRequestsFromFocusedSession(t *testing.T) {
	m := focusedModel(t)
	m.layout.width, m.layout.height = 110, 28
	sess, _ := m.selected()
	for i, r := range m.workspace.sessions {
		if r.ID == sess.ID {
			m.workspace.sessions[i].OpenRequests = 2
			m.workspace.sessions[i].OpenPrompt = "Compare against yesterday"
		}
	}
	if !strings.Contains(ansi.Strip(m.viewDetail(74)), "Compare against yesterday") || !strings.Contains(ansi.Strip(m.focusFactsLine(110)), "Compare against yesterday") {
		t.Fatal("latest open request missing from header")
	}
	pressLeader(t, m, digit('u'))
	m.drainEffects(t)
	if _, ok := surfaceOf[*uidialogs.RequestsSurface](m); !ok {
		t.Fatal("no request panel over focus")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if !m.focused() {
		t.Fatal("lost focused agent")
	}
}

func TestRequestsMarkdownFrame(t *testing.T) {
	m := shotModel()
	m.layout.width, m.layout.height = 83, 22
	var cache requestDetail
	row := uidialogs.RequestRow{Prompt: "**Check** `latency`", Reply: "## Status\n\n- **Ready**\n\n" + strings.Repeat("Another line\n", 25) + "\nLast line"}
	s := &uidialogs.RequestsSurface{SessionID: "auth-refresh", Rows: []uidialogs.RequestRow{row}}
	view := ansi.Strip(m.paintRequests(s, &cache))
	if strings.Contains(view, "**") || strings.Contains(view, "`latency`") || strings.Contains(view, "##") || !strings.Contains(view, "Check latency") || !strings.Contains(view, "Ready") || s.Pages < 2 {
		t.Fatal(view)
	}
	s.Page = s.Pages - 1
	if last := ansi.Strip(m.paintRequests(s, &cache)); !strings.Contains(last, "Last line") {
		t.Fatal(last)
	}
	m.layout.width = 54
	s.Page = 0
	if next := ansi.Strip(m.paintRequests(s, &cache)); !strings.Contains(next, "Check latency") || cache.width >= 54 {
		t.Fatal(next)
	}
}

func TestRequestsRefreshAfterCompletion(t *testing.T) {
	m := buildModel(t)
	m.layout.width, m.layout.height = 112, 30
	createSession(t, m, "network", t.TempDir(), "")
	m.selectSessionRow(t, "network")
	sess, _ := m.selected()
	if err := m.services.store.RecordQuickSendForLaunch(sess, "First"); err != nil {
		t.Fatal(err)
	}
	typeKeys(m, "p")
	m.drainEffects(t)
	s, ok := surfaceOf[*uidialogs.RequestsSurface](m)
	if !ok || len(s.Rows) != 1 {
		t.Fatal("expected one request")
	}
	for i := range m.workspace.sessions {
		if m.workspace.sessions[i].ID == sess.ID {
			m.workspace.sessions[i].Status = "working"
		}
	}
	s.Rows[0].Pending = true
	s.Rows[0].Missing = false
	if view := ansi.Strip(preparedView(m)); !strings.Contains(view, "Waiting for the agent") {
		t.Fatal(view)
	}
	m.refreshOpenRequests(m.workspace.sessions)
	if s.Busy {
		t.Fatal("unchanged poll should not read logs")
	}
	if err := m.services.store.RecordQuickSendForLaunch(sess, "Second"); err != nil {
		t.Fatal(err)
	}
	sess.Status = "idle"
	m.refreshOpenRequests([]store.Session{sess})
	if !s.Busy {
		t.Fatal("completion did not trigger refresh")
	}
	m.drainEffects(t)
	if s.Busy || len(s.Rows) != 2 || s.Rows[s.Cursor].Prompt != "First" {
		t.Fatal(s.Rows, s.Cursor)
	}
	if view := ansi.Strip(preparedView(m)); !strings.Contains(view, "No reply found in recent") {
		t.Fatal(view)
	}
	s.Rows[s.Cursor].Missing = false
	if view := ansi.Strip(preparedView(m)); !strings.Contains(view, "No final reply recorded") {
		t.Fatal(view)
	}
	s.Rows[s.Cursor].Reply = "Build passed"
	s.Rows[s.Cursor].Note = "Shared reply to multiple prompts in this turn"
	if view := ansi.Strip(preparedView(m)); !strings.Contains(view, "Shared reply") || !strings.Contains(view, "Build passed") {
		t.Fatal(view)
	}
}
