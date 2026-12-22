//go:build unit

package repository

import (
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestIntake031_F13_ModerationErrorFilterExcludesCyberPolicy(t *testing.T) {
	where, _ := buildContentModerationLogWhere(service.ContentModerationLogFilter{Result: "error"})
	joined := strings.Join(where, " AND ")
	if !strings.Contains(joined, "cyber_policy") {
		t.Fatalf("error filter does not exclude cyber_policy rows: %s", joined)
	}
}

func TestIntake031_Control_ModerationHitFilterUsesFlagged(t *testing.T) {
	where, _ := buildContentModerationLogWhere(service.ContentModerationLogFilter{Result: "hit"})
	joined := strings.Join(where, " AND ")
	if !strings.Contains(joined, "l.flagged = TRUE") {
		t.Fatalf("expected l.flagged = TRUE, got %s", joined)
	}
}
