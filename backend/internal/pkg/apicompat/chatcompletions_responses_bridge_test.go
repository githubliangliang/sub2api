package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResponsesInputToChatMessages_DeveloperRoleMapsToSystem(t *testing.T) {
	messages, err := responsesInputToChatMessages("", json.RawMessage(`[{"role":"developer","content":"follow project instructions"}]`))
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, "system", messages[0].Role)
	assert.JSONEq(t, `"follow project instructions"`, string(messages[0].Content))
}

func TestResponsesInputToChatMessages_KeepsChatCompletionRoles(t *testing.T) {
	input := json.RawMessage(`[
		{"role":"system","content":"system message"},
		{"role":"user","content":"user message"},
		{"role":"assistant","content":"assistant message"},
		{"role":"tool","content":"tool message"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 4)

	assert.Equal(t, []string{"system", "user", "assistant", "tool"}, chatMessageRoles(messages))
}

func TestResponsesInputToChatMessages_EmptyRoleFallsBackToUser(t *testing.T) {
	messages, err := responsesInputToChatMessages("", json.RawMessage(`[{"role":"","content":"hello"}]`))
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, "user", messages[0].Role)
}

func TestResponsesInputToChatMessages_LeadingDeveloperRolesMergeIntoOneSystem(t *testing.T) {
	input := json.RawMessage(`[
		{"role":" Developer ","content":"one"},
		{"role":"\tDEVELOPER\n","content":"two"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, []string{"system"}, chatMessageRoles(messages))
	assert.JSONEq(t, `"one\n\ntwo"`, string(messages[0].Content))
}

func TestResponsesToChatCompletionsRequest_InstructionsAndInputDeveloperRole(t *testing.T) {
	req := &ResponsesRequest{
		Model:        "gpt-4o",
		Instructions: "Use concise answers.",
		Input: json.RawMessage(`[
			{"role":"developer","content":[{"type":"input_text","text":"Prefer JSON."}]},
			{"role":"user","content":"Hello"}
		]`),
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	require.Len(t, out.Messages, 2)

	assert.Equal(t, []string{"system", "user"}, chatMessageRoles(out.Messages))
	assert.JSONEq(t, `"Use concise answers.\n\nPrefer JSON."`, string(out.Messages[0].Content))
	assert.JSONEq(t, `"Hello"`, string(out.Messages[1].Content))
}

func TestResponsesInputToChatMessages_MidConversationDeveloperBecomesUser(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"message","role":"user","content":[{"type":"input_text","text":"hello"}]},
		{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hi"}]},
		{"type":"message","role":"developer","content":[{"type":"input_text","text":"<model_switch> switched model"}]},
		{"type":"message","role":"system","content":[{"type":"input_text","text":"be terse"}]},
		{"type":"message","role":"user","content":[{"type":"input_text","text":"continue"}]}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 5)

	assert.Equal(t, []string{"user", "assistant", "user", "user", "user"}, chatMessageRoles(messages))
	assert.JSONEq(t, `"<model_switch> switched model"`, string(messages[2].Content))
	assert.JSONEq(t, `"be terse"`, string(messages[3].Content))
}

func TestResponsesToChatCompletionsRequest_TextFormatJsonObject(t *testing.T) {
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Return JSON"}
		]`),
		Text: &ResponsesText{
			Format: json.RawMessage(`{"type":"json_object"}`),
		},
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"json_object"}`, string(out.ResponseFormat))
}

func TestResponsesToChatCompletionsRequest_TextFormatJsonSchema(t *testing.T) {
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Return structured JSON"}
		]`),
		Text: &ResponsesText{
			Format: json.RawMessage(`{
				"type":"json_schema",
				"name":"answer",
				"schema":{
					"type":"object",
					"properties":{"ok":{"type":"boolean"}},
					"required":["ok"],
					"additionalProperties":false
				},
				"strict":true
			}`),
		},
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type":"json_schema",
		"json_schema":{
			"name":"answer",
			"schema":{
				"type":"object",
				"properties":{"ok":{"type":"boolean"}},
				"required":["ok"],
				"additionalProperties":false
			},
			"strict":true
		}
	}`, string(out.ResponseFormat))
}

func TestResponsesToChatCompletionsRequest_ParallelToolCalls(t *testing.T) {
	parallel := false
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Use tools"}
		]`),
		ParallelToolCalls: &parallel,
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	require.NotNil(t, out.ParallelToolCalls)
	assert.False(t, *out.ParallelToolCalls)

	payload, err := json.Marshal(out)
	require.NoError(t, err)
	assert.Contains(t, string(payload), `"parallel_tool_calls":false`)
}

func chatMessageRoles(messages []ChatMessage) []string {
	roles := make([]string, 0, len(messages))
	for _, message := range messages {
		roles = append(roles, message.Role)
	}
	return roles
}

func TestChatToResponsesPreservesRefusal(t *testing.T) {
	const refusal = "The request was declined."

	result := ChatCompletionsResponseToResponses(&ChatCompletionsResponse{
		Choices: []ChatChoice{{
			Message:      ChatMessage{Role: "assistant", Refusal: refusal},
			FinishReason: "content_filter",
		}},
	}, "example-model", nil, false, nil)
	require.Equal(t, "incomplete", result.Status)
	require.Equal(t, "content_filter", result.IncompleteDetails.Reason)
	require.Len(t, result.Output, 1)
	require.Equal(t, []ResponsesContentPart{{Type: "refusal", Refusal: refusal}}, result.Output[0].Content)
}

func TestChatToResponsesStreamsRefusal(t *testing.T) {
	state := NewChatCompletionsToResponsesStreamState("example-model")
	first, rest, stop := "The request ", "was declined.", "content_filter"
	events := ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
		Choices: []ChatChunkChoice{{Delta: ChatDelta{Refusal: &first}}},
	}, state)
	events = append(events, ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
		Choices: []ChatChunkChoice{{Delta: ChatDelta{Refusal: &rest}, FinishReason: &stop}},
	}, state)...)
	events = append(events, FinalizeChatCompletionsResponsesStream(state)...)

	var types []string
	var deltas []string
	require.NotEmpty(t, events)
	terminal := events[len(events)-1]
	require.NotNil(t, terminal.Response)
	require.Len(t, terminal.Response.Output, 1)
	message := terminal.Response.Output[0]
	require.NotEmpty(t, message.ID)

	for i, event := range events {
		types = append(types, event.Type)
		require.Equal(t, i, event.SequenceNumber)
		switch event.Type {
		case "response.refusal.delta", "response.refusal.done":
			require.Equal(t, message.ID, event.ItemID)
			wire, err := json.Marshal(event)
			require.NoError(t, err)
			require.Contains(t, string(wire), `"content_index":0`)
			require.Contains(t, string(wire), `"output_index":0`)
			if event.Type == "response.refusal.delta" {
				deltas = append(deltas, event.Delta)
			} else {
				require.Contains(t, string(wire), `"refusal":"The request was declined."`)
			}
		}
	}
	require.Equal(t, []string{
		"response.created",
		"response.output_item.added",
		"response.content_part.added",
		"response.refusal.delta",
		"response.refusal.delta",
		"response.refusal.done",
		"response.content_part.done",
		"response.output_item.done",
		"response.incomplete",
	}, types)
	require.Equal(t, []string{first, rest}, deltas)
	require.NotNil(t, terminal.Response.IncompleteDetails)
	require.Equal(t, "content_filter", terminal.Response.IncompleteDetails.Reason)
	require.Equal(t, []ResponsesContentPart{{Type: "refusal", Refusal: first + rest}}, message.Content)
}

func TestChatToResponsesSuppressesReasoningFallbackOnRefusalOrContentFilter(t *testing.T) {
	t.Run("non-streaming content_filter with reasoning only", func(t *testing.T) {
		result := ChatCompletionsResponseToResponses(&ChatCompletionsResponse{
			Choices: []ChatChoice{{
				Message:      ChatMessage{Role: "assistant", ReasoningContent: "internal thought"},
				FinishReason: "content_filter",
			}},
		}, "example-model", nil, false, nil)
		require.Equal(t, "incomplete", result.Status)
		require.Equal(t, "content_filter", result.IncompleteDetails.Reason)
		require.Len(t, result.Output, 2)
		require.Equal(t, "reasoning", result.Output[0].Type)
		require.Equal(t, "message", result.Output[1].Type)
		require.Equal(t, []ResponsesContentPart{{Type: "output_text", Text: ""}}, result.Output[1].Content)
	})

	t.Run("streaming refusal with reasoning", func(t *testing.T) {
		state := NewChatCompletionsToResponsesStreamState("example-model")
		thought, refusal, stop := "internal thought", "cannot comply", "stop"
		events := ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
			Choices: []ChatChunkChoice{{Delta: ChatDelta{ReasoningContent: &thought}}},
		}, state)
		events = append(events, ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
			Choices: []ChatChunkChoice{{Delta: ChatDelta{Refusal: &refusal}, FinishReason: &stop}},
		}, state)...)
		events = append(events, FinalizeChatCompletionsResponsesStream(state)...)
		terminal := events[len(events)-1]
		require.NotNil(t, terminal.Response)
		require.Len(t, terminal.Response.Output, 2)
		require.Equal(t, "reasoning", terminal.Response.Output[0].Type)
		require.Equal(t, "message", terminal.Response.Output[1].Type)
		require.Equal(t, []ResponsesContentPart{{Type: "refusal", Refusal: refusal}}, terminal.Response.Output[1].Content)
	})
}
