package sessioncmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/testenv"
)

func TestSendCheckDecidesWhatIsQueued(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("the check in this test is a shell script")
	}
	h := newSessionHarness(t)
	created, err := h.sessions.Create(h.caller.ID, CreateSessionOptions{Name: "worker"})
	testenv.Must(t, err)
	st, err := store.Open(filepath.Join(h.sessions.configDir, "state.db"))
	testenv.Must(t, err)
	defer st.Close()
	dir := t.TempDir()
	script, seen := filepath.Join(dir, "check"), filepath.Join(dir, "seen")
	use := func(body string) {
		t.Helper()
		testenv.Must(t, os.WriteFile(script, []byte("#!/bin/sh\ncat > '"+seen+"'\n"+body+"\n"), 0o755))
	}
	testenv.Must(t, st.SetSetting(store.SendCheckKey, script))

	use("echo 'put it on the board'; exit 10")
	if _, err := h.sessions.Send(h.caller.ID, created.ID, "one"); err == nil || !strings.Contains(err.Error(), "put it on the board") {
		t.Fatalf("a refused send returned %v", err)
	}
	if queued, err := st.QueuedCount(created.ID); err != nil || queued != 0 {
		t.Fatalf("a refused message was queued: %d, %v", queued, err)
	}
	var got sendCheckInput
	data, err := os.ReadFile(seen)
	testenv.Must(t, err)
	testenv.Must(t, json.Unmarshal(data, &got))
	if got.Sender.ID != h.caller.ID || got.Target.ID != created.ID || got.Target.SpawnedBy != h.caller.ID || got.Message != "one" {
		t.Fatalf("the check was given %+v", got)
	}

	use("exit 0")
	if _, err := h.sessions.Send(h.caller.ID, created.ID, "two"); err != nil {
		t.Fatalf("an allowed send: %v", err)
	}
	use("exit 1")
	if _, err := h.sessions.Send(h.caller.ID, created.ID, "three"); err != nil {
		t.Fatalf("a broken check stopped a message: %v", err)
	}
	testenv.Must(t, os.Remove(script))
	if _, err := h.sessions.Send(h.caller.ID, created.ID, "four"); err != nil {
		t.Fatalf("a missing check stopped a message: %v", err)
	}
	failures, err := st.HookFailures()
	if err != nil || len(failures) != 2 || failures[0].Event != store.SendCheckKey {
		t.Fatalf("the two broken checks were recorded as %+v, %v", failures, err)
	}
}
