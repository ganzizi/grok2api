package gateway

import (
	"encoding/json"
	"testing"
)

func TestStripClientReasoningItems(t *testing.T) {
	t.Parallel()
	body := []byte(`{"model":"grok-4.6","input":[{"role":"user","content":[{"type":"input_text","text":"hi"}]},{"type":"reasoning","id":"rs_1","encrypted_content":"cipher"},{"type":"function_call","call_id":"c1","name":"shell","arguments":"{}"},{"type":"function_call_output","call_id":"c1","output":"ok"}]}`)
	stripped, removed := stripClientReasoningItems(body)
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	var payload struct {
		Input []map[string]any `json:"input"`
	}
	if err := json.Unmarshal(stripped, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Input) != 3 {
		t.Fatalf("input len = %d, want 3", len(payload.Input))
	}
	for _, item := range payload.Input {
		if item["type"] == "reasoning" {
			t.Fatal("reasoning item survived the strip")
		}
	}
}

func TestStripClientReasoningItemsNoop(t *testing.T) {
	t.Parallel()
	body := []byte(`{"model":"grok-4.6","input":[{"role":"user","content":[{"type":"input_text","text":"hi"}]}]}`)
	stripped, removed := stripClientReasoningItems(body)
	if removed != 0 {
		t.Fatalf("removed = %d, want 0", removed)
	}
	if string(stripped) != string(body) {
		t.Fatal("body changed without reasoning items")
	}
}

func TestStripClientReasoningItemsMalformedBody(t *testing.T) {
	t.Parallel()
	body := []byte(`not-json`)
	stripped, removed := stripClientReasoningItems(body)
	if removed != 0 || string(stripped) != string(body) {
		t.Fatalf("removed = %d, body = %q", removed, string(stripped))
	}
}
