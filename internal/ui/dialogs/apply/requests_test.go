package apply

import (
	"encoding/json"
	"github.com/YoanWai/agent-manager/clis"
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
	cfg, err := clis.Default()
	if err != nil {
		t.Fatal(err)
	}
	log, started := cfg.CLIs["claude"].Exchanges, agentsession.Launch{Cwd: dir}
	path, err := log.Path(started, "sample")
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
	got := log.Recent(started, "sample", cleanRequest)
	if len(got) != 2 || got[0].Prompt != asked || got[0].Reply != "build passed" || got[1].Prompt != "and tests?" {
		t.Fatal(got)
	}
}

func TestRequestsClippedPrompts(t *testing.T) {
	const prefix = "Which component in this build is still "
	full := prefix + "failing?"
	saved := []store.HumanRequest{{ID: 2, Prompt: prefix}}
	turns := []agentsession.Exchange{{Prompt: full, Reply: "parser"}}
	r := mergeRequests(saved, turns)
	if len(r) != 1 || r[0].Reply != "parser" || r[0].Prompt != full || r[0].Note == "" {
		t.Fatal(r)
	}
	exact := append(saved, store.HumanRequest{ID: 1, Prompt: full})
	if rows := mergeRequests(exact, turns); !rows[0].Missing || rows[1].Reply != "parser" {
		t.Fatal(rows)
	}
	turns = append(turns, agentsession.Exchange{Prompt: prefix + "pending?", Reply: "storage"})
	if rows := mergeRequests(saved, turns); !rows[0].Missing {
		t.Fatal(rows)
	}
	if rows := mergeRequests(exact, turns); !rows[0].Missing {
		t.Fatal("exact reservation hid an ambiguous first line", rows)
	}
	saved[0].Prompt = "Which"
	if rows := mergeRequests(saved, turns[:1]); !rows[0].Missing {
		t.Fatal(rows)
	}
}

func TestRequestsPasteRequiresUniqueTurnAndAnchor(t *testing.T) {
	saved := []store.HumanRequest{{ID: 2, Prompt: "next"}, {ID: 1, Prompt: "[Pasted text #1 +3 lines]"}}
	paste := agentsession.Exchange{Prompt: "one\ntwo\nthree\nfour", Reply: "pasted"}
	turns := []agentsession.Exchange{paste, {Prompt: "next", Reply: "later"}, paste}
	rows := mergeRequests(saved, turns)
	if len(rows) != 3 || rows[1].Reply != "pasted" || rows[1].Note == "" || rows[1].Prompt != paste.Prompt {
		t.Fatal(rows)
	}
	if rows := mergeRequests(saved[1:], turns[:1]); !rows[0].Missing {
		t.Fatal(rows)
	}
	if rows := mergeRequests(saved, append([]agentsession.Exchange{paste}, turns...)); !rows[1].Missing {
		t.Fatal(rows)
	}
}

func TestRequestsCoalescedAndSharedReplies(t *testing.T) {
	saved := []store.HumanRequest{{ID: 3, Prompt: "same"}, {ID: 2, Prompt: "same"}, {ID: 1, Prompt: "earlier"}}
	rows := mergeRequests(saved, []agentsession.Exchange{{Prompt: "earlier", Reply: "both", Shared: true}, {Prompt: "same", Reply: "once"}})
	if len(rows) != 3 || rows[0].Note != "" || rows[1].Note == "" || rows[1].Reply != "once" || rows[2].Note == "" {
		t.Fatal(rows)
	}
}
