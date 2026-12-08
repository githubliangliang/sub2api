//go:build unit

package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntake028S03_HeartbeatAcceptsUnescapedAmpersandInInstructions(t *testing.T) {
	heartbeat := `<heartbeat><automation_id>auto-1</automation_id><current_time_iso>2026-12-07T00:00:00Z</current_time_iso><instructions>Check R&D & QA status for <OrderNo> #1</instructions></heartbeat>`
	require.True(t, validCodexAutomationHeartbeat(heartbeat), "Codex Desktop scheduled heartbeat with unescaped & or angle brackets should be accepted")
}

func TestIntake028S03_ControlPlainHeartbeatAccepted(t *testing.T) {
	heartbeat := `<heartbeat><automation_id>auto-1</automation_id><current_time_iso>2026-12-07T00:00:00Z</current_time_iso><instructions>Run daily summary</instructions></heartbeat>`
	require.True(t, validCodexAutomationHeartbeat(heartbeat))
}
