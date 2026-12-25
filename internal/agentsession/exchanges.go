package agentsession

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Exchange contains only the user's text and the last visible answer before
// the next input. A hidden delivery also ends the preceding exchange.
type Exchange struct {
	Prompt, Reply string
	Shared        bool
	Pending       bool
}

func RecentExchanges(style, cwd, id string, clean func(string) string) []Exchange {
	if !sessionIDPattern.MatchString(id) {
		return nil
	}
	var path string
	switch style {
	case "antigravity":
		root := antigravityRoot(managerEnv)
		if root == "" {
			return nil
		}
		dir := filepath.Join(root, "brain", id, ".system_generated", "logs")
		path = filepath.Join(dir, "transcript_full.jsonl")
		if _, err := os.Stat(path); os.IsNotExist(err) {
			path = filepath.Join(dir, "transcript.jsonl")
		}
	case "codex":
		root := codexRoot(managerEnv)
		if root == "" {
			return nil
		}
		files, _ := filepath.Glob(filepath.Join(root, "*", "*", "*", "rollout-*-"+id+".jsonl"))
		if len(files) != 1 {
			return nil
		}
		path = files[0]
		if found, _, err := codexMeta(path); err != nil || found != id {
			return nil
		}
	default:
		var err error
		path, err = TranscriptPath(style, cwd, id)
		if err != nil {
			return nil
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	// Only loaded on demand. Skip the first partial record of a long log.
	start := max(0, info.Size()-(8<<20))
	raw := make([]byte, info.Size()-start)
	if _, err = file.ReadAt(raw, start); err != nil {
		return nil
	}
	data := string(raw)
	if start > 0 {
		_, data, _ = strings.Cut(data, "\n")
	}
	var turns []Exchange
	// Codex can accept several user messages within a single running task.
	// Only an explicit task boundary allows sharing its final answer.
	first := -1
	inTask := false
	for line := range strings.SplitSeq(data, "\n") {
		role, value := exchangeText(style, line)
		switch role {
		case "start", "end":
			first = -1
			inTask = role == "start"
		case "user":
			prompt := clean(value)
			if prompt == "" {
				first = -1
				continue
			}
			if !inTask || first < 0 || turns[first].Reply != "" {
				first = len(turns)
			}
			turns = append(turns, Exchange{Prompt: prompt})
		case "assistant":
			if first < 0 || value == "" {
				continue
			}
			for i := first; i < len(turns); i++ {
				turns[i].Reply = value
				turns[i].Shared = len(turns)-first > 1
			}
		}
	}
	if first >= 0 {
		for i := first; i < len(turns); i++ {
			turns[i].Pending = turns[i].Reply == ""
		}
	}
	return turns[max(0, len(turns)-100):]
}

func exchangeText(style, line string) (string, string) {
	switch style {
	case "antigravity":
		var e struct {
			Type, Source, Status, Content string
			Tools                         []json.RawMessage `json:"tool_calls"`
		}
		if !strings.Contains(line, "USER_INPUT") && !strings.Contains(line, "PLANNER_RESPONSE") {
			return "", ""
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
				return "user", ""
			}
			return "user", strings.TrimSpace(body[:end])
		case "PLANNER_RESPONSE":
			if e.Source == "MODEL" && e.Status == "DONE" && len(e.Tools) == 0 {
				return "assistant", strings.TrimSpace(e.Content)
			}
		}
	case "codex":
		if strings.Contains(line, "event_msg") && (strings.Contains(line, "task_started") || strings.Contains(line, "task_complete") || strings.Contains(line, "turn_aborted")) {
			var event struct {
				Type    string
				Payload struct{ Type string }
			}
			if json.Unmarshal([]byte(line), &event) == nil && event.Type == "event_msg" {
				switch event.Payload.Type {
				case "task_started":
					return "start", ""
				case "task_complete", "turn_aborted":
					return "end", ""
				}
			}
		}
		var entry struct {
			Type    string
			Payload struct {
				Type, Role, Phase string
				Content           []contentItem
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
		text := strings.TrimSpace(strings.Join(blocks, "\n"))
		if p.Role == "user" && (strings.HasPrefix(text, "# AGENTS.md instructions for ") || strings.HasPrefix(text, "<environment_context>")) {
			return "", ""
		}
		return p.Role, text
	case "claude":
		var e claudeEntry
		if json.Unmarshal([]byte(line), &e) == nil && !e.IsSidechain && !e.IsMeta {
			if text := contentText(e.Message.Content); text != "" {
				return e.Type, text
			}
		}
	case "pi", "omp":
		var e piEntry
		if json.Unmarshal([]byte(line), &e) == nil && e.Type == "message" {
			if e.Message.Synthetic || e.Message.Attribution == "agent" {
				if e.Message.Role == "user" {
					return "user", ""
				}
				return "", ""
			}
			if text := contentText(e.Message.Content); text != "" {
				return e.Message.Role, text
			}
		}
	}
	return "", ""
}
