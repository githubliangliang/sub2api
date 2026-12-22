//go:build unit

package apicompat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIntake031_F06_AnthropicServerToolsExcludedFromChat(t *testing.T) {
	tools := []AnthropicTool{
		{Type: "code_execution_20250825", Name: "code_execution"},
		{Type: "web_fetch_20250910", Name: "web_fetch"},
		{Name: "get_weather", Description: "weather", InputSchema: json.RawMessage(`{"type":"object"}`)},
	}
	got := anthropicToolsToChatTools(tools)
	if len(got) != 1 || got[0].Function.Name != "get_weather" {
		t.Fatalf("expected only custom function tool get_weather, got %d tools: %+v", len(got), got)
	}
}

func TestIntake031_F06_AnthropicServerToolsExcludedFromResponses(t *testing.T) {
	tools := []AnthropicTool{
		{Type: "code_execution_20250825", Name: "code_execution"},
		{Name: "get_weather", Description: "weather", InputSchema: json.RawMessage(`{"type":"object"}`)},
	}
	got := convertAnthropicToolsToResponses(tools)
	if len(got) != 1 || got[0].Name != "get_weather" {
		t.Fatalf("expected only custom function tool get_weather, got %d tools: %+v", len(got), got)
	}
}

func TestIntake031_Control_AnthropicCustomFunctionToolPreserved(t *testing.T) {
	tools := []AnthropicTool{
		{Name: "get_weather", Description: "weather", InputSchema: json.RawMessage(`{"type":"object"}`)},
	}
	chatTools := anthropicToolsToChatTools(tools)
	respTools := convertAnthropicToolsToResponses(tools)
	if len(chatTools) != 1 || chatTools[0].Function.Name != "get_weather" {
		t.Fatalf("custom chat tool lost: %+v", chatTools)
	}
	if len(respTools) != 1 || respTools[0].Name != "get_weather" {
		t.Fatalf("custom responses tool lost: %+v", respTools)
	}
}

func TestIntake031_F07_MidTurnSystemKeptInPlace(t *testing.T) {
	rawInput := json.RawMessage(`[
		{"type":"message","role":"system","content":"Initial system"},
		{"type":"message","role":"user","content":"Hello"},
		{"type":"message","role":"assistant","content":"Hi"},
		{"type":"message","role":"system","content":"Mid-turn reminder"},
		{"type":"message","role":"user","content":"Continue"}
	]`)
	sysRaw, _, err := convertResponsesInputToAnthropic("", rawInput, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(sysRaw), "Mid-turn reminder") {
		t.Fatalf("mid-turn system message was hoisted into top-level system: %s", string(sysRaw))
	}
}
