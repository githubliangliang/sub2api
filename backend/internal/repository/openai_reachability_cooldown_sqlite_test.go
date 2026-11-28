//go:build unit

package repository

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOpenAIReachabilityCooldownPersistsAndRecoversSQLite(t *testing.T) {
	ctx := t.Context()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	baseURL := "http://" + listener.Addr().String()
	require.NoError(t, listener.Close())

	repo, client := newOllamaCloudUsageSQLiteRepository(t)
	_, err = repo.sql.ExecContext(ctx, `CREATE TABLE scheduler_outbox(id INTEGER PRIMARY KEY AUTOINCREMENT,event_type TEXT NOT NULL,account_id INTEGER,group_id INTEGER,payload TEXT,created_at DATETIME DEFAULT CURRENT_TIMESTAMP,dedup_key TEXT UNIQUE)`)
	require.NoError(t, err)
	makeAccount := func(name string, priority int, upstream string) *service.Account {
		row, err := client.Account.Create().SetName(name).SetPlatform(service.PlatformOpenAI).SetType(service.AccountTypeAPIKey).
			SetStatus(service.StatusActive).SetSchedulable(true).SetPriority(priority).
			SetCredentials(map[string]any{"api_key": "fixture", "base_url": upstream}).Save(ctx)
		require.NoError(t, err)
		account, err := repo.GetByID(ctx, row.ID)
		require.NoError(t, err)
		return account
	}
	unreachable := makeAccount("unreachable", 0, baseURL)
	standby := makeAccount("standby", 1, "https://api.openai.com")
	cfg := &config.Config{RunMode: config.RunModeSimple, Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{AllowInsecureHTTP: true}}}
	upstream := cacheHitHTTPUpstream{&http.Client{Timeout: time.Second, Transport: &http.Transport{}}}
	svc := service.NewOpenAIGatewayService(repo, nil, nil, nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, upstream, nil, nil, nil, nil, nil, nil, nil, nil)
	const body = `{"model":"gpt-5.1","input":"fixture"}`
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("POST", "/v1/responses", strings.NewReader(body))
	now := time.Now()
	_, err = svc.Forward(ctx, c, unreachable, []byte(body))
	var failover *service.UpstreamFailoverError
	require.ErrorAs(t, err, &failover)
	require.Empty(t, rec.Body.String())

	persisted, err := repo.GetByID(ctx, unreachable.ID)
	require.NoError(t, err)
	require.NotNil(t, persisted.TempUnschedulableUntil)
	require.WithinDuration(t, now.Add(30*time.Second), *persisted.TempUnschedulableUntil, time.Second)
	var events int
	rows, err := repo.sql.QueryContext(ctx, `SELECT count(*) FROM scheduler_outbox WHERE account_id=? AND event_type=?`,
		unreachable.ID, service.SchedulerOutboxEventAccountChanged)
	require.NoError(t, err)
	require.True(t, rows.Next())
	require.NoError(t, rows.Scan(&events))
	require.NoError(t, rows.Close())
	require.Equal(t, 1, events)
	selected, err := svc.SelectAccountForModel(ctx, nil, "", "gpt-5.1")
	require.NoError(t, err)
	require.Equal(t, standby.ID, selected.ID)

	_, err = repo.sql.ExecContext(ctx, `UPDATE accounts SET temp_unschedulable_until = ? WHERE id = ?`, now.Add(-time.Second), unreachable.ID)
	require.NoError(t, err)
	selected, err = svc.SelectAccountForModel(ctx, nil, "", "gpt-5.1")
	require.NoError(t, err)
	require.Equal(t, unreachable.ID, selected.ID)
}
