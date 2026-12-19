package runtime

import (
	"strconv"
	"strings"

	"github.com/YoanWai/agent-manager/internal/tmux"
	tea "github.com/charmbracelet/bubbletea"
)

type ProbeHost interface {
	ReportErr(text string)
	// Grounded reports whether a probe asked with generation still owns the
	// foreground: not a quit, and no newer press since.
	Grounded(generation uint64) bool
	ListClear() bool
	Enter(sessionID string) tea.Cmd
}

// ApplyProbe enters focus once the dead-pane probe has run, while the
// selection and the foreground it was asked for still hold.
func ApplyProbe(h ProbeHost, request ProbeRequest, err error) tea.Cmd {
	if err != nil {
		h.ReportErr(err.Error())
		return nil
	}
	if !h.Grounded(request.Generation) || !h.ListClear() {
		return nil
	}
	return h.Enter(request.SessionID)
}

type DetachHost interface {
	ReportErr(text string)
	// Warn puts a caveat on the status bar, which a refused request is.
	Warn(text string)
	Refresh()
	Quitting() bool
	TakenSinceDetach() bool
	Name(sessionID string) string
	Focused(sessionID string) bool
	Review(sessionID string) tea.Cmd
	Editor(sessionID string) tea.Cmd
	// Jump selects the nth agent of the list, from 1.
	Jump(n int) tea.Cmd
	// NextWaiting selects the next agent after this one that waits on the user.
	NextWaiting(sessionID string) tea.Cmd
	// Step selects the agent delta places from this one in the list.
	Step(sessionID string, delta int) tea.Cmd
}

// ApplyDetach opens the view a session asked for before it detached. The
// marker is already cleared, so a request the user moved past stays on the
// status bar instead of vanishing; moving the cursor is not moving past it.
func ApplyDetach(h DetachHost, request DetachRequest, result Detach, err error) tea.Cmd {
	if err != nil {
		h.ReportErr(err.Error())
		return nil
	}
	if result.ClearErr != nil {
		h.ReportErr(result.ClearErr.Error())
		h.Refresh()
		return nil
	}
	if h.Quitting() {
		return nil
	}
	if result.Request == "" {
		h.Refresh()
		return nil
	}
	if h.TakenSinceDetach() {
		h.Warn("the " + result.Request + " asked for in " + h.Name(request.SessionID) + " did not open: something else took the screen first; ask again")
		h.Refresh()
		return nil
	}
	// The leader's requests leave the session they came from, so they run
	// whether or not that session is still in the list.
	if digit, ok := strings.CutPrefix(result.Request, tmux.RequestJump); ok {
		if n, err := strconv.Atoi(digit); err == nil {
			return h.Jump(n)
		}
	}
	switch result.Request {
	case tmux.RequestWaiting:
		return h.NextWaiting(request.SessionID)
	case tmux.RequestNext:
		return h.Step(request.SessionID, 1)
	case tmux.RequestPrev:
		return h.Step(request.SessionID, -1)
	}
	if !h.Focused(request.SessionID) {
		h.ReportErr("the session that asked for it has left the list")
		h.Refresh()
		return nil
	}
	switch result.Request {
	case tmux.RequestReview:
		return h.Review(request.SessionID)
	case tmux.RequestEditor:
		return h.Editor(request.SessionID)
	}
	h.Refresh()
	return nil
}

type InputHost interface {
	ReportErr(text string)
	Landed(sessionID string)
	Hold(candidate Candidate)
	Recorded(sessionID, prompt string)
}

// ApplyInput lands one queued write: the echo it asks for, the composer draft
// an enter captured, and the prompt a receipt recorded.
func ApplyInput(h InputHost, result Result, err error) {
	if err != nil {
		h.ReportErr(err.Error())
		return
	}
	if result.InputID != "" {
		h.Landed(result.InputID)
	}
	if result.Candidate != nil {
		h.Hold(*result.Candidate)
	}
	if result.PromptID != "" {
		h.Recorded(result.PromptID, result.Prompt)
	}
}
