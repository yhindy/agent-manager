package ui

import (
	"fmt"
	"strings"

	"github.com/YoanWai/agent-manager/internal/store"
	uidialogs "github.com/YoanWai/agent-manager/internal/ui/dialogs"
	uiapply "github.com/YoanWai/agent-manager/internal/ui/dialogs/apply"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) openRequests() tea.Cmd {
	sess, ok := m.selected()
	if !ok || m.isShell(sess.Tool) {
		m.reportErr("Select a local agent to see your requests")
		return nil
	}
	m.clearErr()
	m.gens.dialog++
	var cache requestDetail
	s := &uidialogs.RequestsSurface{SessionID: sess.ID, Gen: m.gens.dialog, Busy: true}
	s.Paint = func(view *uidialogs.RequestsSurface) string { return m.paintRequests(view, &cache) }
	s.Run = func(row uidialogs.RequestRow) tea.Cmd {
		return m.runRequests(uiapply.RequestsEffect{SessionID: s.SessionID, Created: sess.CreatedAt, Gen: s.Gen, Toggle: store.HumanRequest{ID: row.ID, Prompt: row.Prompt, Handled: row.Handled}})
	}
	m.push(s)
	return s.Run(uidialogs.RequestRow{})
}

func (m *Model) runRequests(e uiapply.RequestsEffect) tea.Cmd {
	m.enqueueEffect(e, 0, false)
	return m.nextEffectCmd()
}

func requestRunning(status string) bool {
	return status == "working" || status == "starting"
}

// Refresh on completion or a new transcript, never on every status poll.
func (m *Model) refreshOpenRequests(sessions []store.Session) {
	s, ok := surfaceOf[*uidialogs.RequestsSurface](m)
	if !ok || s.Busy {
		return
	}
	prev, ok := m.sessionByID(s.SessionID)
	if !ok {
		return
	}
	for _, next := range sessions {
		if next.ID != prev.ID || !next.CreatedAt.Equal(prev.CreatedAt) {
			continue
		}
		if (requestRunning(prev.Status) && !requestRunning(next.Status)) || prev.AgentSessionID != next.AgentSessionID {
			s.Busy = true
			m.enqueueEffect(uiapply.RequestsEffect{SessionID: s.SessionID, Created: next.CreatedAt, Gen: s.Gen}, 0, false)
		}
		return
	}
}

func (m *Model) applyRequests(e uiapply.RequestsEffect, rows []uiapply.RequestRow, err error) {
	s, ok := surfaceOf[*uidialogs.RequestsSurface](m)
	if !ok || s.Gen != e.Gen {
		return
	}
	s.Busy = false
	if err != nil {
		m.reportErr(err.Error())
		return
	}
	// Keep the same request and page when new history arrives.
	target := e.Toggle
	page := 0
	refreshing := target.Prompt == "" && s.Cursor < len(s.Rows)
	if refreshing {
		old := s.Rows[s.Cursor]
		target.ID, target.Prompt = old.ID, old.Prompt
		page = s.Page
	}
	s.Rows = make([]uidialogs.RequestRow, len(rows))
	s.Cursor = min(s.Cursor, max(0, len(rows)-1))
	s.Page = 0
	for i, row := range rows {
		s.Rows[i] = uidialogs.RequestRow{ID: row.ID, Prompt: row.Prompt, Reply: row.Reply, Handled: row.Handled, Note: row.Note, Pending: row.Pending, Missing: row.Missing}
		if target.Prompt != "" && ((target.ID != 0 && row.ID == target.ID) || (target.ID == 0 && (row.ID == 0) == refreshing && row.Prompt == target.Prompt)) {
			s.Cursor, s.Page = i, page
			target.Prompt = ""
		}
	}
}

// A poll or a caret blink repaints the card. Parse only when its content,
// theme or width changes, and release the detail when the card closes.
type requestDetail struct {
	row     uidialogs.RequestRow
	palette theme.Theme
	width   int
	lines   []string
	waiting bool
}

func (m *Model) requestSummary(raw string) string {
	if v, ok := m.workspace.requestPreviews[raw]; ok {
		return v
	}
	if m.workspace.requestPreviews == nil || len(m.workspace.requestPreviews) >= 256 {
		m.workspace.requestPreviews = make(map[string]string)
	}
	value := uidialogs.RequestSummary(raw)
	m.workspace.requestPreviews[raw] = value
	return value
}

func (m *Model) paintRequests(s *uidialogs.RequestsSurface, cache *requestDetail) string {
	sess, _ := m.sessionByID(s.SessionID)
	width := max(24, min(96, m.layout.width-4))
	inner := uidialogs.CardInnerWidth(width)
	trim := func(v string) string { return ansi.Truncate(presentation.EscapeControlsInline(v), inner, "…") }
	hints := s.Footer()
	title := trim("Your requests · " + sess.Name)
	if len(s.Rows) == 0 {
		msg := "No requests captured yet. Try a quick prompt with Space."
		if s.Busy {
			msg = "Loading requests…"
		}
		return m.CardSized(width, title, ansi.Wrap(msg, inner, ""), hints)
	}
	open := 0
	for _, r := range s.Rows {
		if r.ID != 0 && !r.Handled {
			open++
		}
	}
	status := fmt.Sprintf("%d open   ·   %s   ·   %s   ·   %d of %d", open, sess.Tool, sess.Status, s.Cursor+1, len(s.Rows))
	if s.Busy {
		status += "   ·   updating"
	}
	lines := []string{theme.KeyStyle().Render(trim(status)), ""}
	room := max(5, m.layout.height-m.cardChromeRows(hints))
	s.Visible = min(len(s.Rows), max(1, min(7, (room-3)/3)))
	s.Start = max(0, min(s.Cursor-s.Visible/2, len(s.Rows)-s.Visible))
	for i := s.Start; i < s.Start+s.Visible; i++ {
		r := s.Rows[i]
		state, style := "open", theme.KeyStyle()
		if r.Handled {
			state, style = "handled", theme.DoneStyle()
		} else if r.ID == 0 {
			state, style = "history", theme.MutedStyle()
		}
		mark := "  "
		text := theme.MutedStyle()
		if i == s.Cursor {
			mark = m.glyphs().SelectionGlyph + " "
			text = theme.ValueStyle().Bold(true)
		}
		prompt := m.requestSummary(r.Prompt)
		lines = append(lines, style.Render(fmt.Sprintf("%s%-8s", mark, state))+text.Render(ansi.Truncate(prompt, max(1, inner-10), "…")))
	}
	r := s.Rows[s.Cursor]
	waiting := r.Pending && requestRunning(sess.Status)
	if cache.waiting != waiting || cache.row != r || cache.palette != theme.Current() || cache.width != inner {
		styles := uidialogs.MarkdownStyles{
			Body: theme.ValueStyle(), Heading: theme.SectionStyle(), Muted: theme.MutedStyle(),
			Code: theme.ValueStyle().Foreground(theme.ColorAccent2()),
			Link: theme.ValueStyle().Foreground(theme.ColorAccent()).Underline(true),
		}
		reply := r.Reply
		if reply == "" {
			reply = "No final reply recorded for this turn."
			if waiting {
				reply = "Waiting for the agent to finish this turn…"
			}
			if r.Missing {
				reply = "No reply found in recent conversation history."
			}
		}
		detail := styles.Exchange(r.Prompt, reply, inner)
		if r.Note != "" {
			note := strings.Split(ansi.Wrap(r.Note, inner, ""), "\n")
			for i, line := range note {
				note[i] = styles.Muted.Render(line)
			}
			detail = append(note, detail...)
		}
		*cache = requestDetail{row: r, palette: theme.Current(), width: inner, waiting: waiting, lines: detail}
	}
	detail := cache.lines
	pageSize := max(1, room-len(lines)-1)
	s.Pages = (len(detail) + pageSize - 1) / pageSize
	s.Page = min(s.Page, s.Pages-1)
	label := ""
	if s.Pages > 1 {
		label = fmt.Sprintf("  page %d/%d", s.Page+1, s.Pages)
	}
	lines = append(lines, theme.SubtleStyle().Render(trim(strings.Repeat("─", max(0, inner-len(label)))+label)))
	start := s.Page * pageSize
	for _, line := range detail[start:min(len(detail), start+pageSize)] {
		lines = append(lines, line)
	}
	return m.CardSized(width, title, strings.Join(lines, "\n"), hints)
}
