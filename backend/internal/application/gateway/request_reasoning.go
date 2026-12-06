package gateway

import (
	"encoding/json"
	"strings"
)

// stripClientReasoningItems removes every client-replayed reasoning item from
// a native Responses request. Encrypted reasoning is only decryptable by the
// account that produced it; after account rotation xAI silently answers without
// thinking instead of rejecting the request, so unverified opaque reasoning
// must not be forwarded. The server-side replay cache can still inject items
// that belong to the serving account after this strip.
func stripClientReasoningItems(body []byte) ([]byte, int) {
	var payload map[string]json.RawMessage
	if json.Unmarshal(body, &payload) != nil {
		return body, 0
	}
	rawInput, ok := payload["input"]
	if !ok {
		return body, 0
	}
	var input []json.RawMessage
	if json.Unmarshal(rawInput, &input) != nil {
		return body, 0
	}
	filtered := make([]json.RawMessage, 0, len(input))
	removed := 0
	for _, item := range input {
		var typed struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(item, &typed) == nil && strings.EqualFold(strings.TrimSpace(typed.Type), "reasoning") {
			removed++
			continue
		}
		filtered = append(filtered, item)
	}
	if removed == 0 {
		return body, 0
	}
	encoded, err := json.Marshal(filtered)
	if err != nil {
		return body, 0
	}
	payload["input"] = encoded
	updated, err := json.Marshal(payload)
	if err != nil {
		return body, 0
	}
	return updated, removed
}
