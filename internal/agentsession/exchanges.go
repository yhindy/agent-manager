package agentsession

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Exchange contains only the user's text and the last visible answer before
// the next input. A hidden delivery also ends the preceding exchange.
type Exchange struct{ Prompt, Reply string }

func RecentExchanges(style, cwd, id string, clean func(string) string) []Exchange {
	if !sessionIDPattern.MatchString(id) {
		return nil
	}
	var path string
	if style == "codex" {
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
	} else {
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
	active := false
	for line := range strings.SplitSeq(data, "\n") {
		role, text := exchangeText(style, line)
		if role == "user" {
			text = clean(text)
			active = text != ""
			if active {
				turns = append(turns, Exchange{Prompt: text})
			}
		} else if role == "assistant" && active && text != "" {
			turns[len(turns)-1].Reply = text
		}
	}
	return turns[max(0, len(turns)-100):]
}

func exchangeText(style, line string) (string, string) {
	switch style {
	case "codex":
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
