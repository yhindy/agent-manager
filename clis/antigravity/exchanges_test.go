package antigravity

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/clitest"
)

func TestRecentExchanges(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	dir := filepath.Join(root, ".gemini", "antigravity-cli", "brain", "abc", ".system_generated", "logs")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := `{"type":"USER_INPUT","source":"USER_EXPLICIT","status":"DONE","content":"<USER_REQUEST>\nfirst\nline two\n</USER_REQUEST>\n<ADDITIONAL_METADATA>hidden"}
{"type":"PLANNER_RESPONSE","source":"MODEL","status":"DONE","content":"checking","tool_calls":[{}]}
{"type":"PLANNER_RESPONSE","source":"MODEL","status":"DONE","content":"**answer**"}
{"type":"USER_INPUT","source":"USER_EXPLICIT","status":"DONE","content":"<USER_REQUEST>second</USER_REQUEST>"}
{"type":"USER_INPUT","source":"USER_EXPLICIT","status":"DONE","content":"<USER_REQUEST>relay</USER_REQUEST>"}
{"type":"PLANNER_RESPONSE","source":"MODEL","status":"DONE","content":"private"}
{"type":"USER_INPUT","source":"USER_EXPLICIT","status":"DONE","content":"<USER_REQUEST>third</USER_REQUEST>"}
{"type":"PLANNER_RESPONSE","source":"MODEL","status":"DONE","content":"checking","tool_calls":[{}]}
`
	for _, name := range []string{"transcript.jsonl", "transcript_full.jsonl"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		got := clitest.Load(t, CLI).Exchanges.Recent(agentsession.Launch{Cwd: root}, "abc", func(s string) string {
			if s == "relay" {
				return ""
			}
			return s
		})
		if len(got) != 3 || got[0].Prompt != "first\nline two" || got[0].Reply != "**answer**" || got[1].Reply != "" || got[1].Pending || !got[2].Pending || got[2].Reply != "" {
			t.Fatal(got)
		}
	}
}
