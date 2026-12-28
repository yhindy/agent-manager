package pi

import (
	"encoding/json"

	"github.com/YoanWai/agent-manager/internal/agentsession"
)

func exchangeRecord(line string) (role, text string) {
	return ExchangeRecord(line, func([]byte) bool { return false })
}

// ExchangeRecord reads one line of the session file, for pi and the CLIs built
// on it. untyped picks out the records nobody typed.
func ExchangeRecord(line string, untyped func(record []byte) bool) (role, text string) {
	var entry fileEntry
	if json.Unmarshal([]byte(line), &entry) != nil || entry.Type != "message" {
		return "", ""
	}
	if untyped([]byte(line)) {
		if entry.Message.Role == agentsession.RoleUser {
			return agentsession.RoleUser, ""
		}
		return "", ""
	}
	if text := agentsession.ContentText(entry.Message.Content); text != "" {
		return entry.Message.Role, text
	}
	return "", ""
}
