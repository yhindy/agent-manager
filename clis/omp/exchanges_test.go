package omp

import "testing"

func TestExchangeRecordReadsATypedPrompt(t *testing.T) {
	role, text := exchangeRecord(`{"type":"message","message":{"role":"user","content":"ask"}}`)
	if role != "user" || text != "ask" {
		t.Fatal(role, text)
	}
	for _, line := range []string{
		`{"type":"message","message":{"role":"user","content":"steer","attribution":"agent"}}`,
		`{"type":"message","message":{"role":"user","content":"steer","synthetic":true}}`,
	} {
		if role, text := exchangeRecord(line); role != "user" || text != "" {
			t.Fatalf("a message omp wrote itself reads as %q %q", role, text)
		}
	}
}
