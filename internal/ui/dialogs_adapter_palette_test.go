package ui

import (
	"strings"
	"testing"

	uidialogs "github.com/YoanWai/agent-manager/internal/ui/dialogs"
	tea "github.com/charmbracelet/bubbletea"
)

func typeKeys(m *Model, text string) {
	for _, r := range text {
		m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestCtrlKOpensThePaletteAndEnterOpensTheAgent(t *testing.T) {
	m := shotModel()
	m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlK})
	palette, ok := surfaceOf[*uidialogs.PaletteSurface](m)
	if !ok {
		t.Fatal("ctrl+k did not open the palette")
	}
	if view := m.paintPalette(&palette.Palette); !strings.Contains(view, "auth-refresh") || !strings.Contains(view, "ctrl+b 3") {
		t.Fatalf("the palette does not list auth-refresh with its leader key:\n%s", view)
	}
	typeKeys(m, "auth")
	before := m.gens.foreground
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if _, open := surfaceOf[*uidialogs.PaletteSurface](m); open {
		t.Fatal("the palette stayed open after enter")
	}
	if sess, _ := m.selected(); sess.Name != "auth-refresh" || m.gens.foreground == before {
		t.Fatalf("selected %q (opened=%v), want auth-refresh opened", sess.Name, m.gens.foreground != before)
	}
	if m.focus.palette.recent[0] != paletteAgentPrefix+"auth-refresh" {
		t.Fatalf("recent %v, want the agent remembered", m.focus.palette.recent)
	}
}

func TestThePaletteRunsAnActionAsItsKey(t *testing.T) {
	m := shotModel()
	m.handleKey(tea.KeyMsg{Type: tea.KeyF13})
	typeKeys(m, "search list")
	if item, _ := mustPalette(t, m).Selected(); item.ID != paletteActionPrefix+"search" {
		t.Fatalf("top match %q, want the archived view", item.ID)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.rail.Searching() {
		t.Fatal("running search from the palette did not open the list's search")
	}
}

func TestInAFocusedAgentOnlyF13OpensThePalette(t *testing.T) {
	m := focusedModel(t)
	if m.paletteKey(tea.KeyMsg{Type: tea.KeyCtrlK}) {
		t.Fatal("ctrl+k was taken from the focused agent")
	}
	if !m.paletteKey(tea.KeyMsg{Type: tea.KeyF13}) {
		t.Fatal("f13 did not open the palette over the focused agent")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyF13})
	mustPalette(t, m)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if _, open := surfaceOf[*uidialogs.PaletteSurface](m); open || !m.focused() {
		t.Fatalf("esc left palette=%v focused=%v, want the agent focused again", open, m.focused())
	}
}

func mustPalette(t *testing.T, m *Model) *uidialogs.PaletteSurface {
	t.Helper()
	palette, ok := surfaceOf[*uidialogs.PaletteSurface](m)
	if !ok {
		t.Fatal("the palette is not open")
	}
	return palette
}

func TestThePaletteHidesAndShowsTheFooter(t *testing.T) {
	m := shotModel()
	shown := m.viewFooter()
	if shown == "" {
		t.Fatal("the footer is empty before hiding it")
	}
	bodyShown := m.listBodyHeightForFooter(shown)
	m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlK})
	typeKeys(m, "hide footer")
	if item, _ := mustPalette(t, m).Selected(); item.ID != paletteToggleFooter {
		t.Fatalf("top match %q, want the footer toggle", item.ID)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.prefs.hideFooter || m.viewFooter() != "" {
		t.Fatalf("hideFooter=%v footer=%q, want it hidden", m.prefs.hideFooter, m.viewFooter())
	}
	if got := m.settings.Cache.Value("hide_footer"); got != "on" {
		t.Fatalf("hide_footer cached as %q, want on", got)
	}
	if got := m.listBodyHeightForFooter(""); got <= bodyShown {
		t.Fatalf("body height %d with no footer, want more than %d", got, bodyShown)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlK})
	typeKeys(m, "show footer")
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if m.prefs.hideFooter || m.viewFooter() == "" {
		t.Fatal("show footer did not bring the footer back")
	}
}
