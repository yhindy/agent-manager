package claude

import "testing"

func TestExchangeRecordReadsATypedPrompt(t *testing.T) {
	role, text := exchangeRecord(`{"type":"user","message":{"content":"ask"}}`)
	if role != "user" || text != "ask" {
		t.Fatal(role, text)
	}
}
