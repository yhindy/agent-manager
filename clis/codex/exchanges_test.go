package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/clitest"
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
	got := clitest.Load(t, CLI).Exchanges.Recent(agentsession.Launch{Cwd: dir}, "abc", func(s string) string {
		if strings.HasPrefix(s, "[agent-manager]") {
			return ""
		}
		return s
	})
	if len(got) != 2 || got[0].Reply != "actual answer" || got[1].Prompt != "follow-up" || got[1].Reply != "" {
		t.Fatal(got)
	}
}

func TestRecentExchangesSharedTask(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CODEX_HOME", root)
	dir := filepath.Join(root, "sessions", "2026", "12", "24")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := `{"type":"session_meta","payload":{"session_id":"abc"}}
{"type":"event_msg","payload":{"type":"task_started"}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"cancelled"}]}}
{"type":"event_msg","payload":{"type":"turn_aborted"}}
{"type":"event_msg","payload":{"type":"task_started"}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"main"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"commentary","content":[{"type":"output_text","text":"checking"}]}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"extra"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"both"}]}}
{"type":"event_msg","payload":{"type":"task_complete"}}
{"type":"event_msg","payload":{"type":"task_started"}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"unanswered"}]}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"relay"}]}}
{"type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"relay answer"}]}}
`
	if err := os.WriteFile(filepath.Join(dir, "rollout-t-abc.jsonl"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got := clitest.Load(t, CLI).Exchanges.Recent(agentsession.Launch{Cwd: root}, "abc", func(s string) string {
		if s == "relay" {
			return ""
		}
		return s
	})
	if len(got) != 4 || got[0].Reply != "" || got[0].Pending || got[1].Reply != "both" || !got[1].Shared || got[2].Reply != "both" || !got[2].Shared || got[3].Reply != "" {
		t.Fatal(got)
	}
}
