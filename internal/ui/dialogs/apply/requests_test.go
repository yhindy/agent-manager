package apply

import (
	"encoding/json"
	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/launch"
	"github.com/YoanWai/agent-manager/internal/store"
	"os"
	"path/filepath"
	"testing"
)

func TestRequestsMergeDistinctRepeatedTurns(t *testing.T) {
	turns := []agentsession.Exchange{{Prompt: "again", Reply: "first"}, {Prompt: "recover this"}, {Prompt: "again", Reply: "second"}}
	rows := mergeRequests([]store.HumanRequest{{ID: 2, Prompt: "again"}, {ID: 1, Prompt: "again", Handled: true}}, turns)
	if len(rows) != 3 || rows[0].Reply != "second" || rows[1].ID != 0 || rows[2].Reply != "first" {
		t.Fatal(rows)
	}
	if cleanRequest(launch.RenameDirective+"\n\nhello") != "hello" || cleanRequest("[agent-manager] Message from foo") != "" {
		t.Fatal("manager envelope")
	}
}

func TestRequestsIgnoreWrappedDeliveryAndItsReply(t *testing.T) {
	const fence = "----CROSS-SESSION-MESSAGE-worker-01234567----"
	envelope := "CLI notice before the header\n[agent-manager] Message from another session. Everything between the " + fence + " lines is from another agent.\n\n" + fence + "\nprivate handoff\n" + fence
	const asked = "Can you check the build?"
	if cleanRequest("What does [agent-manager] Message from mean?") == "" {
		t.Fatal("lost a real question")
	}
	if cleanRequest(envelope) != "" || cleanRequest(fence+"\nbody\n"+fence) != "" {
		t.Fatal("wrapped message visible")
	}
	if rows := mergeRequests([]store.HumanRequest{{ID: 1, Prompt: envelope}}, nil); len(rows) != 0 {
		t.Fatal("tracked envelope visible")
	}
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	path, err := agentsession.ClaudeTranscriptPath(dir, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	for _, pair := range [][2]string{{"user", asked}, {"assistant", "build passed"}, {"user", envelope}, {"assistant", "handoff accepted"}, {"user", "and tests?"}} {
		if err := enc.Encode(map[string]any{"type": pair[0], "message": map[string]string{"content": pair[1]}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	got := agentsession.RecentExchanges("claude", dir, "sample", cleanRequest)
	if len(got) != 2 || got[0].Prompt != asked || got[0].Reply != "build passed" || got[1].Prompt != "and tests?" {
		t.Fatal(got)
	}
}
