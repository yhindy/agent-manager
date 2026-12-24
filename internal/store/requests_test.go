package store

import (
	"github.com/YoanWai/agent-manager/internal/testenv"
	"testing"
)

func TestHumanRequestsSurviveCoordination(t *testing.T) {
	s := newTestStore(t)
	for _, sess := range []Session{{ID: "a", OpenPrompt: "first"}, {ID: "b", SpawnedBy: "a", OpenPrompt: "agent assignment"}} {
		testenv.Must(t, s.CreateSession(sess))
	}
	a, err := s.Get("a")
	testenv.Must(t, err)
	testenv.Must(t, s.RecordQuickSendForLaunch(a, "second"))
	testenv.Must(t, s.SetLastPromptForLaunch(a, "third"))
	for range 20 {
		testenv.Must(t, s.SetLastPrompt("a", "agent chatter"))
	}
	requests, err := s.HumanRequests("a")
	testenv.Must(t, err)
	if len(requests) != 3 || requests[0].Prompt != "third" || requests[2].Prompt != "first" {
		t.Fatal(requests)
	}
	if s.SetRequestHandled("b", requests[0].ID, true) == nil {
		t.Fatal("wrong session changed request")
	}
	testenv.Must(t, s.SetRequestHandled("a", requests[0].ID, true))
	sessions, err := s.ListSessions(true)
	testenv.Must(t, err)
	for _, sess := range sessions {
		if sess.ID == "a" && (sess.OpenRequests != 2 || sess.OpenPrompt != "second") {
			t.Fatal(sess)
		}
		if sess.ID == "b" && sess.OpenRequests != 0 {
			t.Fatal(sess)
		}
	}
	testenv.Must(t, s.SetRequestHandled("a", requests[0].ID, false))
	testenv.Must(t, s.Delete("a"))
	got, err := s.HumanRequests("a")
	testenv.Must(t, err)
	if len(got) != 0 {
		t.Fatal(got)
	}
}
