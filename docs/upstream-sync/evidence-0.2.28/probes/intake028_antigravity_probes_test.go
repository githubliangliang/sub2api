//go:build unit

package antigravity

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestIntake028S10_SafetyFinishReasonMapsToRefusal(t *testing.T) {
	geminiResp := []byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":""}]},"finishReason":"SAFETY"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":0}}`)
	claudeResp, _, err := TransformGeminiToClaude(geminiResp, "claude-sonnet-5-5")
	require.NoError(t, err)
	require.Equal(t, "refusal", gjson.GetBytes(claudeResp, "stop_reason").String(), "SAFETY finishReason should map to Claude stop_reason=refusal")
}

func TestIntake028S10_ControlStopFinishReasonMapsToEndTurn(t *testing.T) {
	geminiResp := []byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":2}}`)
	claudeResp, _, err := TransformGeminiToClaude(geminiResp, "claude-sonnet-5-5")
	require.NoError(t, err)
	require.Equal(t, "end_turn", gjson.GetBytes(claudeResp, "stop_reason").String())
}
