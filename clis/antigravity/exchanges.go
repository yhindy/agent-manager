package antigravity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/YoanWai/agent-manager/internal/agentsession"
)

func exchangesPath(launch agentsession.Launch, id string) (string, error) {
	root := stateDir(launch.Env)
	if root == "" {
		return "", os.ErrNotExist
	}
	dir := filepath.Join(root, "brain", id, ".system_generated", "logs")
	path := filepath.Join(dir, "transcript_full.jsonl")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = filepath.Join(dir, "transcript.jsonl")
	}
	return path, nil
}

func exchangeRecord(line string) (role, text string) {
	if !strings.Contains(line, "USER_INPUT") && !strings.Contains(line, "PLANNER_RESPONSE") {
		return "", ""
	}
	var e struct {
		Type, Source, Status, Content string
		Tools                         []json.RawMessage `json:"tool_calls"`
	}
	if json.Unmarshal([]byte(line), &e) != nil {
		return "", ""
	}
	switch e.Type {
	case "USER_INPUT":
		// Never include CLI context, settings or injected tool metadata.
		body, ok := strings.CutPrefix(strings.TrimSpace(e.Content), "<USER_REQUEST>")
		end := strings.LastIndex(body, "</USER_REQUEST>")
		if !ok || end < 0 || e.Source != "USER_EXPLICIT" || e.Status != "DONE" {
			return agentsession.RoleUser, ""
		}
		return agentsession.RoleUser, strings.TrimSpace(body[:end])
	case "PLANNER_RESPONSE":
		if e.Source == "MODEL" && e.Status == "DONE" && len(e.Tools) == 0 {
			return agentsession.RoleAssistant, strings.TrimSpace(e.Content)
		}
	}
	return "", ""
}
