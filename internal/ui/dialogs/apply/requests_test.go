package apply

import (
	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/launch"
	"github.com/YoanWai/agent-manager/internal/store"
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
