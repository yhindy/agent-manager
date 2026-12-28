package claude

import (
	"encoding/json"

	"github.com/YoanWai/agent-manager/internal/agentsession"
)

func exchangeRecord(line string) (role, text string) {
	var entry transcriptEntry
	if json.Unmarshal([]byte(line), &entry) != nil || entry.IsSidechain || entry.IsMeta {
		return "", ""
	}
	if text := agentsession.ContentText(entry.Message.Content); text != "" {
		return entry.Type, text
	}
	return "", ""
}
