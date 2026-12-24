package agentsession

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecentExchangesOmitAgentChatter(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CODEX_HOME", root)
	dir := filepath.Join(root, "sessions", "2026", "12", "24")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "rollout-t-abc.jsonl")
	data := `{"type":"session_meta","payload":{"session_id":"abc"}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"# AGENTS.md instructions for here"}]}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"first"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"actual answer"}]}}
` + strings.Repeat(`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"[agent-manager] message"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"to another agent"}]}}
`, 20) + `{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"follow-up"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"commentary","content":[{"type":"output_text","text":"checking"}]}}
`
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got := RecentExchanges("codex", dir, "abc", func(s string) string {
		if strings.HasPrefix(s, "[agent-manager]") {
			return ""
		}
		return s
	})
	if len(got) != 2 || got[0].Reply != "actual answer" || got[1].Prompt != "follow-up" || got[1].Reply != "" {
		t.Fatal(got)
	}
}

func TestExchangeTextSharedTools(t *testing.T) {
	for style, line := range map[string]string{
		"claude": `{"type":"user","message":{"content":"ask"}}`,
		"pi":     `{"type":"message","message":{"role":"user","content":[{"type":"text","text":"ask"}]}}`,
		"omp":    `{"type":"message","message":{"role":"user","content":"ask"}}`,
	} {
		role, text := exchangeText(style, line)
		if role != "user" || text != "ask" {
			t.Fatal(style, role, text)
		}
	}
}
