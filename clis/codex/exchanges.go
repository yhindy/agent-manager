package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/YoanWai/agent-manager/internal/agentsession"
)

func exchangesPath(launch agentsession.Launch, id string) (string, error) {
	root := sessionsDir(launch.Env)
	if root == "" {
		return "", os.ErrNotExist
	}
	files, err := filepath.Glob(filepath.Join(root, "*", "*", "*", "rollout-*-"+id+".jsonl"))
	if err != nil {
		return "", err
	}
	if len(files) != 1 {
		return "", os.ErrNotExist
	}
	found, _, err := meta(files[0])
	if err != nil {
		return "", err
	}
	if found != id {
		return "", os.ErrNotExist
	}
	return files[0], nil
}

func exchangeRecord(line string) (role, text string) {
	if strings.Contains(line, "event_msg") && (strings.Contains(line, "task_started") || strings.Contains(line, "task_complete") || strings.Contains(line, "turn_aborted")) {
		var event struct {
			Type    string
			Payload struct{ Type string }
		}
		if json.Unmarshal([]byte(line), &event) == nil && event.Type == "event_msg" {
			switch event.Payload.Type {
			case "task_started":
				return agentsession.RoleTaskStart, ""
			case "task_complete", "turn_aborted":
				return agentsession.RoleTaskEnd, ""
			}
		}
	}
	var entry struct {
		Type    string
		Payload struct {
			Type, Role, Phase string
			Content           []struct{ Type, Text string }
		}
	}
	if !strings.Contains(line, "response_item") || json.Unmarshal([]byte(line), &entry) != nil || entry.Type != "response_item" || entry.Payload.Type != "message" {
		return "", ""
	}
	p := entry.Payload
	if p.Role == "assistant" && p.Phase != "" && p.Phase != "final_answer" {
		return "", ""
	}
	var blocks []string
	for _, part := range p.Content {
		if part.Type == "input_text" || part.Type == "output_text" {
			blocks = append(blocks, part.Text)
		}
	}
	text = strings.TrimSpace(strings.Join(blocks, "\n"))
	if p.Role == "user" && (strings.HasPrefix(text, "# AGENTS.md instructions for ") || strings.HasPrefix(text, "<environment_context>")) {
		return "", ""
	}
	return p.Role, text
}
