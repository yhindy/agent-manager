package dialogs

import (
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	tea "github.com/charmbracelet/bubbletea"
)

type RequestRow struct {
	ID                  int64
	Prompt, Reply, Note string
	Pending, Missing    bool
	Handled             bool
}

type RequestsSurface struct {
	SessionID                           string
	Gen                                 uint64
	Rows                                []RequestRow
	Busy                                bool
	Cursor, Start, Visible, Page, Pages int
	Paint                               func(*RequestsSurface) string
	Run                                 func(RequestRow) tea.Cmd
}

func (s *RequestsSurface) Key(h surface.Host, k tea.KeyMsg) (bool, tea.Cmd) {
	if k.Paste {
		return true, nil
	}
	if k.Type == tea.KeyEsc {
		h.Pop()
		return true, nil
	}
	if s.Busy {
		return true, nil
	}
	switch k.String() {
	case "up", "k":
		s.selectRow(s.Cursor - 1)
	case "down", "j":
		s.selectRow(s.Cursor + 1)
	case "left", "pgup":
		s.Page = max(0, s.Page-1)
	case "right", "pgdown":
		s.Page = min(max(0, s.Pages-1), s.Page+1)
	case "enter", "r":
		var row RequestRow
		if k.Type == tea.KeyEnter {
			if len(s.Rows) == 0 {
				return true, nil
			}
			row = s.Rows[s.Cursor]
		}
		s.Busy = true
		return true, s.Run(row)
	}
	return true, nil
}
func (s *RequestsSurface) selectRow(i int) {
	if i >= 0 && i < len(s.Rows) {
		s.Cursor = i
		s.Page = 0
	}
}
func (s *RequestsSurface) Click(h surface.Host, line int) tea.Cmd {
	if !s.Busy && line >= 2 && line < 2+s.Visible {
		s.selectRow(s.Start + line - 2)
	}
	return nil
}
func (s *RequestsSurface) Wheel(h surface.Host, k tea.KeyMsg) tea.Cmd {
	_, cmd := s.Key(h, k)
	return cmd
}
func (s *RequestsSurface) View(surface.Host, string) string { return s.Paint(s) }
func (s *RequestsSurface) Footer() [][2]string {
	if len(s.Rows) == 0 {
		return [][2]string{{"r", "refresh"}, {"esc", "close"}}
	}
	r := s.Rows[s.Cursor]
	action := "mark handled"
	if r.Handled {
		action = "reopen"
	} else if r.ID == 0 {
		action = "track"
	}
	return [][2]string{{"↑↓", "select"}, {"↵", action}, {"←", "prev"}, {"→", "next page"}, {"r", "refresh"}, {"esc", "close"}}
}
func (*RequestsSurface) Owner() surface.Owner { return surface.Manager }
func (*RequestsSurface) Dismissible() bool    { return true }
func (*RequestsSurface) Leave(surface.Host)   {}
