package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestResponsesHistoryObjectArgumentsAndToolCommentary(t *testing.T) {
	request := &ResponsesRequest{Model: "fixture", Input: json.RawMessage(`[
		{"role":"user","content":"start"},
		{"type":"reasoning","summary":[{"type":"summary_text","text":"plan"}]},
		{"type":"message","role":"assistant","content":"before"},
		{"type":"message","role":"assistant","content":{"type":"input_image","image_url":"https://example.test/assistant.png"}},
		{"type":"function_call","name":"a","call_id":"call_a","arguments":{"n":9007199254740993}},
		{"type":"message","role":"assistant","content":"between"},
		{"type":"function_call","name":"b","call_id":"call_b","arguments":null},
		{"type":"message","role":"assistant","content":"after"},
		{"type":"function_call_output","call_id":"call_a","output":[{"type":"input_image","image_url":"data:image/png;base64,YQ=="}]},
		{"type":"function_call_output","call_id":"call_b","output":"done b"},
		{"type":"function_call","name":"c","call_id":"call_c","arguments":"{\"n\":3}"},
		{"type":"function_call_output","call_id":"call_c","output":"done c"}
	]`)}
	chat, err := ResponsesToChatCompletionsRequest(request)
	require.NoError(t, err)
	require.Len(t, chat.Messages, 7)
	assistant := chat.Messages[1]
	require.Equal(t, "assistant", assistant.Role)
	require.Equal(t, "plan", assistant.ReasoningContent)
	require.JSONEq(t, `[
		{"type":"text","text":"before"},
		{"type":"image_url","image_url":{"url":"https://example.test/assistant.png"}},
		{"type":"text","text":"between"},
		{"type":"text","text":"after"}
	]`, string(assistant.Content))
	require.Len(t, assistant.ToolCalls, 2)
	require.Equal(t, `{"n":9007199254740993}`, assistant.ToolCalls[0].Function.Arguments)
	require.Equal(t, "{}", assistant.ToolCalls[1].Function.Arguments)
	require.Equal(t, "call_a", chat.Messages[2].ToolCallID)
	require.Equal(t, "call_b", chat.Messages[3].ToolCallID)
	require.Contains(t, string(chat.Messages[4].Content), "data:image/png;base64,YQ==")
	require.Equal(t, "assistant", chat.Messages[5].Role)
	require.Equal(t, `{"n":3}`, chat.Messages[5].ToolCalls[0].Function.Arguments)
	require.Equal(t, "call_c", chat.Messages[6].ToolCallID)

	anthropic, err := ResponsesToAnthropicRequest(request)
	require.NoError(t, err)
	wire, err := json.Marshal(anthropic)
	require.NoError(t, err)
	require.Contains(t, string(wire), "9007199254740993")
	require.Contains(t, string(wire), "done c")
}

func TestChatStreamMixedToolCallIndicesAndLengthTerminal(t *testing.T) {
	state := NewChatCompletionsToResponsesStreamState("fixture")
	var events []ResponsesStreamEvent
	for _, wire := range []string{
		`{"choices":[{"delta":{"tool_calls":[{"id":"call_a","function":{"name":"a","arguments":"{\"a\":"}}]}}]}`,
		`{"choices":[{"delta":{"content":"after A","tool_calls":[{"index":0,"id":"call_b","function":{"name":"b","arguments":"{\"b\":"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"id":"call_a","function":{"arguments":"1}"}},{"index":0,"function":{"arguments":"2}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":9,"id":"call_a","function":{"arguments":""}},{"function":{"name":"c","arguments":"{\"c\":"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"function":{"arguments":"3}"}}]},"finish_reason":"length"}],"usage":{"prompt_tokens":4,"completion_tokens":7,"total_tokens":11}}`,
	} {
		var chunk ChatCompletionsChunk
		require.NoError(t, json.Unmarshal([]byte(wire), &chunk))
		events = append(events, ChatCompletionsChunkToResponsesEvents(&chunk, state)...)
	}
	require.NoError(t, state.ValidateToolCallArguments())
	events = append(events, FinalizeChatCompletionsResponsesStream(state)...)
	require.Empty(t, FinalizeChatCompletionsResponsesStream(state))
	terminal := events[len(events)-1]
	require.Equal(t, "response.incomplete", terminal.Type)
	require.Equal(t, "incomplete", terminal.Response.Status)
	require.Equal(t, "max_output_tokens", terminal.Response.IncompleteDetails.Reason)
	require.Equal(t, 11, terminal.Response.Usage.TotalTokens)
	require.Len(t, terminal.Response.Output, 4)
	require.Equal(t, `{"a":1}`, terminal.Response.Output[0].Arguments)
	require.Equal(t, "after A", terminal.Response.Output[1].Content[0].Text)
	require.Equal(t, `{"b":2}`, terminal.Response.Output[2].Arguments)
	require.Equal(t, `{"c":3}`, terminal.Response.Output[3].Arguments)
	for i, event := range events {
		require.Equal(t, i, event.SequenceNumber)
		if event.Type == "response.output_item.done" {
			require.Equal(t, event.Item.ID, terminal.Response.Output[event.OutputIndex].ID)
		}
	}
}

func TestAnthropicBridgesPreserveURLImages(t *testing.T) {
	var req AnthropicRequest
	require.NoError(t, json.Unmarshal([]byte(`{"model":"fixture","max_tokens":10,"messages":[
		{"role":"user","content":[{"type":"image","source":{"type":"url","url":"https://example.test/direct.png"}},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"YQ=="}},{"type":"image","source":{"type":"url"}}]},
		{"role":"assistant","content":[{"type":"tool_use","id":"call_a","name":"lookup","input":{}}]},
		{"role":"user","content":[{"type":"tool_result","tool_use_id":"call_a","content":[{"type":"text","text":"found"},{"type":"image","source":{"type":"url","url":"https://example.test/tool.png"}}]}]}
	]}`), &req))
	for _, convert := range []func() (any, error){
		func() (any, error) { return AnthropicToResponses(&req) },
		func() (any, error) { return AnthropicToChatCompletionsRequest(&req) },
	} {
		result, err := convert()
		require.NoError(t, err)
		wire, err := json.Marshal(result)
		require.NoError(t, err)
		for _, image := range []string{"https://example.test/direct.png", "data:image/png;base64,YQ==", "https://example.test/tool.png"} {
			require.Contains(t, string(wire), image)
		}
		require.NotContains(t, string(wire), `"image_url":""`)
	}
}

func TestAnthropicReasoningUsageIsBoundedAndPresenceAware(t *testing.T) {
	for _, tc := range []struct {
		name, details string
		want          string
	}{
		{"missing", "{}", ""},
		{"null", `{"thinking_tokens":null}`, ""},
		{"zero", `{"thinking_tokens":0}`, "0"},
		{"negative", `{"thinking_tokens":-1}`, ""},
		{"reported", `{"thinking_tokens":3}`, "3"},
		{"bounded", `{"thinking_tokens":9}`, "5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response AnthropicResponse
			require.NoError(t, json.Unmarshal([]byte(`{"usage":{"input_tokens":2,"output_tokens":5,"output_tokens_details":`+tc.details+`}}`), &response))
			converted := AnthropicToResponsesResponse(&response)
			responses, err := json.Marshal(converted)
			require.NoError(t, err)
			chat, err := json.Marshal(ResponsesToChatCompletions(converted, "fixture"))
			require.NoError(t, err)
			require.Equal(t, tc.want, gjson.GetBytes(responses, "usage.output_tokens_details.reasoning_tokens").Raw)
			require.Equal(t, tc.want, gjson.GetBytes(chat, "usage.completion_tokens_details.reasoning_tokens").Raw)
			require.EqualValues(t, 7, gjson.GetBytes(responses, "usage.total_tokens").Int())
			require.EqualValues(t, 7, gjson.GetBytes(chat, "usage.total_tokens").Int())
		})
	}
}
