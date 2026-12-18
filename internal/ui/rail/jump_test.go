package rail

import "testing"

func jumpSnapshot() Snapshot {
	return Snapshot{
		Groups: []string{"work", "work/api"},
		Sessions: []Session{
			{ID: "a", Name: "a", Status: "idle"},
			{ID: "shell", Name: "shell", Status: "idle", IsShell: true},
			{ID: "b", Name: "b", Group: "work", Status: "waiting"},
			{ID: "c", Name: "c", Group: "work/api", Status: "working"},
			{ID: "d", Name: "d", Group: "work/api", Status: "finished"},
		},
	}
}

func TestNthAgentCountsAgentsInListOrderSkippingShells(t *testing.T) {
	model := New([]string{"work"})
	model.Reconcile(jumpSnapshot())
	for n, want := range map[int]string{1: "a", 2: "b", 3: "c", 4: "d"} {
		if got, ok := model.NthAgent(n); !ok || got != want {
			t.Fatalf("NthAgent(%d) = %q, %v; want %q (folded groups keep their numbers)", n, got, ok, want)
		}
	}
	for _, n := range []int{0, 5, 10} {
		if got, ok := model.NthAgent(n); ok {
			t.Fatalf("NthAgent(%d) = %q, want none", n, got)
		}
	}
	if slots := model.JumpSlot(); slots["shell"] != 0 || slots["d"] != 4 {
		t.Fatalf("JumpSlot = %v", slots)
	}
}

func TestNextAttentionCyclesWaitingAgentsAndWraps(t *testing.T) {
	model := New(nil)
	model.Reconcile(jumpSnapshot())
	steps := []struct{ from, want string }{
		{"a", "b"}, {"b", "d"}, {"d", "b"}, {"c", "d"}, {"", "b"},
	}
	for _, step := range steps {
		if got, ok := model.NextAttention(step.from); !ok || got != step.want {
			t.Fatalf("NextAttention(%q) = %q, %v; want %q", step.from, got, ok, step.want)
		}
	}
}

func TestNextAttentionSkipsTheOnlyWaitingAgentItStartsFrom(t *testing.T) {
	model := New(nil)
	model.Reconcile(Snapshot{Sessions: []Session{{ID: "a", Status: "waiting"}, {ID: "b", Status: "idle"}}})
	if got, ok := model.NextAttention("a"); ok {
		t.Fatalf("NextAttention from the only waiting agent = %q, want none", got)
	}
}

func TestRevealOpensFoldedGroupsAndSavesThem(t *testing.T) {
	model := New([]string{"work", "work/api"})
	model.Reconcile(jumpSnapshot())
	decision, ok := model.Reveal("d")
	if !ok {
		t.Fatal("Reveal could not reach a session in a folded group")
	}
	if id, _ := model.SelectedSession(); id != "d" {
		t.Fatalf("selected %q, want d", id)
	}
	if model.IsCollapsed("work") || model.IsCollapsed("work/api") {
		t.Fatal("groups above the session stayed folded")
	}
	if !decision.SelectionChanged || decision.SelectionEffect != SelectionEffectPreview {
		t.Fatalf("decision %+v does not move the preview", decision)
	}
	if len(decision.Mutations) != 1 || decision.Mutations[0].Kind != SaveCollapsed {
		t.Fatalf("mutations %+v, want one fold save", decision.Mutations)
	}
	if intent := decision.WithIntent(Focus).Intent; intent.Kind != Focus || intent.Target.SessionID != "d" {
		t.Fatalf("intent %+v", intent)
	}
}

func TestRevealOfAMissingSessionFails(t *testing.T) {
	model := New(nil)
	model.Reconcile(jumpSnapshot())
	if _, ok := model.Reveal("gone"); ok {
		t.Fatal("Reveal reached a session that is not listed")
	}
}
