//go:build unit

package securityaudit

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Minimal valid 1x1 PNG padded past 256 base64 chars with a valid IEND trailer.
func intake028ValidPNGDataURI() string {
	// PNG header + IHDR + large tEXt chunk + IEND so base64 > 256 bytes and valid PNG magic/trailer.
	raw := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	raw = append(raw, make([]byte, 220)...)
	raw = append(raw, 0x00, 0x00, 0x00, 0x00, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
}

func TestIntake028F08_InlineBase64ImageStrippedBeforeAudit(t *testing.T) {
	uri := intake028ValidPNGDataURI()
	body := `{"model":"gpt-5.4","messages":[{"role":"user","content":"describe this ` + uri + ` please"}]}`
	snap, err := ExtractPromptSnapshot(Request{
		Protocol: "chat_completions",
		Body:     []byte(body),
	})
	require.NoError(t, err)
	require.False(t, strings.Contains(snap.FullPrompt, uri[len("data:image/png;base64,"):]), "verified inline base64 image payload should be stripped before prompt audit scan")
}

func TestIntake028F08_ControlPlainTextPromptUnchanged(t *testing.T) {
	body := `{"model":"gpt-5.4","messages":[{"role":"user","content":"hello world plain prompt"}]}`
	snap, err := ExtractPromptSnapshot(Request{
		Protocol: "chat_completions",
		Body:     []byte(body),
	})
	require.NoError(t, err)
	require.Contains(t, snap.FullPrompt, "hello world plain prompt")
}
