//go:build unit

package service

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

func TestIntake031_F01_CodexFallbackVersionMeetsAstraFloor(t *testing.T) {
	if CompareVersions(codexCLIVersion, "0.177.0") < 0 {
		t.Fatalf("codexCLIVersion=%q is below bundled GPT-6.3 Astra floor 0.177.0", codexCLIVersion)
	}
}

func TestIntake031_F02_ResponsesSSEEmptyDataDiscarded(t *testing.T) {
	stream := "event: keepalive\ndata:\n\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_1\"}}\n\n"
	sc := newOpenAISSEJSONDocumentScanner(bufio.NewScanner(strings.NewReader(stream)))
	var events []string
	for sc.Scan() {
		events = append(events, sc.Text())
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("unexpected scanner err: %v", err)
	}
	if len(events) != 1 || !strings.Contains(events[0], "response.completed") {
		t.Fatalf("expected 1 non-empty JSON event, got %d: %#v", len(events), events)
	}
}

func TestIntake031_S04_GPT63CodexOAuthKeepsSystemAsDeveloper(t *testing.T) {
	reqBody := map[string]any{
		"model": openai.GPT63ModelID,
		"input": []any{
			map[string]any{"type": "message", "role": "system", "content": "Be concise."},
			map[string]any{"type": "message", "role": "user", "content": "Hello"},
		},
	}
	_ = applyCodexOAuthTransform(reqBody, false, false)
	input, _ := reqBody["input"].([]any)
	foundDev := false
	for _, raw := range input {
		m, _ := raw.(map[string]any)
		if m["role"] == "developer" && m["content"] == "Be concise." {
			foundDev = true
		}
	}
	if !foundDev {
		t.Fatalf("expected system message to remain in input as developer role; got instructions=%v input=%#v", reqBody["instructions"], input)
	}
	if inst, _ := reqBody["instructions"].(string); strings.TrimSpace(inst) != "" {
		t.Fatalf("expected top-level instructions to remain empty (not mirrored uncached) for GPT-6.3, got instructions=%q", inst)
	}
}

func TestIntake031_S05_CodexOAuthPreservesMaxOutputTokens(t *testing.T) {
	reqBody := map[string]any{
		"model":             openai.GPT63ModelID,
		"max_output_tokens": 1024,
		"input": []any{
			map[string]any{"type": "message", "role": "user", "content": "Hello"},
		},
	}
	_ = applyCodexOAuthTransform(reqBody, false, false)
	if _, ok := reqBody["max_output_tokens"]; !ok {
		t.Fatalf("expected max_output_tokens to be preserved on Codex OAuth transform")
	}
}

func TestIntake031_S13_GrokReasoningSummaryAndEmptyDrop(t *testing.T) {
	in := []byte(`{"model":"grok-4","input":[{"type":"reasoning","id":"rs_1","encrypted_content":"enc_abc"},{"type":"message","role":"user","content":"hi"}]}`)
	sanitized, err := sanitizeGrokResponsesInput(in)
	if err != nil {
		t.Fatalf("sanitize error: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(sanitized, &doc); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	items, _ := doc["input"].([]any)
	first, _ := items[0].(map[string]any)
	if _, hasSummary := first["summary"]; !hasSummary {
		t.Fatalf("expected reasoning item to include summary array, got %s", string(sanitized))
	}

	retried, changed, err := trimGrokInvalidEncryptedContentRetryBody(in)
	if err != nil {
		t.Fatalf("trim error: %v", err)
	}
	if !changed || strings.Contains(string(retried), `"type":"reasoning"`) {
		t.Fatalf("expected hollow reasoning item to be dropped after encrypted_content strip, got changed=%v body=%s", changed, string(retried))
	}
}

func TestIntake031_Control_CodexOAuthPreservesRegularUserInput(t *testing.T) {
	reqBody := map[string]any{
		"model": openai.GPT63ModelID,
		"input": []any{
			map[string]any{"type": "message", "role": "user", "content": "Hello world"},
		},
	}
	_ = applyCodexOAuthTransform(reqBody, false, false)
	input, _ := reqBody["input"].([]any)
	if len(input) == 0 {
		t.Fatalf("expected user input preserved")
	}
}
