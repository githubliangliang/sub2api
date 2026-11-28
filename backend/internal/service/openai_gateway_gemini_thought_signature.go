package service

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// AI Studio requires a signature when replaying assistant tool calls. Keep
// any signature already supplied by the caller and use the native Gemini
// placeholder for calls whose signatures were lost in a protocol conversion.
func ensureGeminiChatThoughtSignatures(targetURL string, body []byte) []byte {
	target, err := url.Parse(targetURL)
	if err != nil || !strings.EqualFold(target.Hostname(), "generativelanguage.googleapis.com") {
		return body
	}
	messages := gjson.GetBytes(body, "messages")
	if !messages.IsArray() {
		return body
	}
	for i, message := range messages.Array() {
		calls := message.Get("tool_calls")
		if message.Get("role").String() != "assistant" || !calls.IsArray() {
			continue
		}
		for j, call := range calls.Array() {
			if !call.IsObject() || call.Get("extra_content.google.thought_signature").String() != "" {
				continue
			}
			path := "messages." + strconv.Itoa(i) + ".tool_calls." + strconv.Itoa(j) + ".extra_content.google.thought_signature"
			if updated, err := sjson.SetBytes(body, path, geminiDummyThoughtSignature); err == nil {
				body = updated
			}
		}
	}
	return body
}
