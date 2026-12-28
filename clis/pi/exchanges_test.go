package pi

import "testing"

func TestExchangeRecordReadsATypedPrompt(t *testing.T) {
	role, text := exchangeRecord(`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"ask"}]}}`)
	if role != "user" || text != "ask" {
		t.Fatal(role, text)
	}
}
