//go:build unit

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestGPT63CooldownSQLiteReload(t *testing.T) {
	repo, client := newGrokCatalogSQLiteTestRepository(t)
	ctx := context.Background()
	row, err := client.Account.Create().SetName("astra").SetPlatform(service.PlatformOpenAI).SetType(service.AccountTypeOAuth).
		SetCredentials(map[string]any{"model_mapping": map[string]any{"alias": "openai/gpt-6.3-astra", "other": "gpt-6.2-sol"}}).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.SetModelRateLimit(ctx, row.ID, "gpt-6.3-astra", time.Now().Add(time.Minute), "overloaded"))
	account, err := repo.GetByID(ctx, row.ID)
	require.NoError(t, err)
	require.False(t, account.IsSchedulableForModel("alias"))
	require.True(t, account.IsSchedulableForModel("other"))
	require.NoError(t, repo.SetModelRateLimit(ctx, row.ID, "gpt-6.3-astra", time.Now().Add(-time.Minute)))
	account, err = repo.GetByID(ctx, row.ID)
	require.NoError(t, err)
	require.True(t, account.IsSchedulableForModel("alias"))
}

func TestGPT63TTLSettlementSQLiteDedupAndFixedWindows(t *testing.T) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()))
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{
		`CREATE TABLE usage_billing_dedup (id INTEGER PRIMARY KEY AUTOINCREMENT, request_id TEXT, api_key_id INTEGER, request_fingerprint TEXT, UNIQUE(request_id,api_key_id))`,
		`CREATE TABLE usage_billing_dedup_archive (request_id TEXT, api_key_id INTEGER, request_fingerprint TEXT)`,
		`CREATE TABLE users (id INTEGER PRIMARY KEY,balance REAL,frozen_balance REAL DEFAULT 0,deleted_at DATETIME,updated_at DATETIME)`,
		`CREATE TABLE api_keys (id INTEGER PRIMARY KEY,quota REAL,quota_used REAL,status TEXT,usage_5h REAL,usage_1d REAL,usage_7d REAL,window_5h_start DATETIME,window_1d_start DATETIME,window_7d_start DATETIME,deleted_at DATETIME,updated_at DATETIME)`,
		`CREATE TABLE accounts (id INTEGER PRIMARY KEY,extra TEXT,deleted_at DATETIME,updated_at DATETIME)`,
		`CREATE TABLE scheduler_outbox (id INTEGER PRIMARY KEY AUTOINCREMENT,event_type TEXT,account_id INTEGER,group_id INTEGER,payload TEXT,created_at DATETIME DEFAULT CURRENT_TIMESTAMP,dedup_key TEXT UNIQUE)`,
		`INSERT INTO users(id,balance) VALUES(1,10)`,
		`INSERT INTO api_keys(id,quota,quota_used,status,usage_5h,usage_1d,usage_7d,window_5h_start,window_1d_start,window_7d_start) VALUES(2,100,0,'active',0,0,0,'2020-01-01','2020-01-01','2020-01-01')`,
	} {
		_, err = db.Exec(q)
		require.NoError(t, err)
	}
	now := time.Now().UTC()
	daily := now.Add(12 * time.Hour).Format(time.RFC3339)
	weekly := now.Add(5 * 24 * time.Hour).Format(time.RFC3339)
	extra := map[string]any{"quota_limit": 100, "quota_used": 0, "quota_daily_limit": 100, "quota_daily_used": 0, "quota_weekly_limit": 100, "quota_weekly_used": 0, "quota_daily_reset_mode": "fixed", "quota_weekly_reset_mode": "fixed", "quota_daily_reset_at": daily, "quota_weekly_reset_at": weekly, "quota_daily_start": now.Format(time.RFC3339), "quota_weekly_start": now.Format(time.RFC3339), "quota_reset_timezone": "UTC"}
	b, err := json.Marshal(extra)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO accounts(id,extra) VALUES(3,?)`, string(b))
	require.NoError(t, err)
	pricing := service.NewBillingService(nil, nil)
	tokens := service.UsageTokens{InputTokens: 30, OutputTokens: 10, CacheCreationTokens: 60, CacheCreation30mTokens: 40, CacheCreation12hTokens: 20, CacheReadTokens: 30}
	cost, err := pricing.CalculateCostUnified(service.CostInput{Model: "gpt-6.3-astra", Tokens: tokens, ServiceTier: "priority", RateMultiplier: 1})
	require.NoError(t, err)
	require.InDelta(t, .002904, cost.TotalCost, 1e-12)
	accountCost, err := pricing.CalculateCostUnified(service.CostInput{Model: "gpt-6.3-astra", Tokens: tokens, ServiceTier: "priority", RateMultiplier: .3})
	require.NoError(t, err)
	cmd := &service.UsageBillingCommand{RequestID: "astra-ttl", APIKeyID: 2, UserID: 1, AccountID: 3, AccountType: service.AccountTypeAPIKey, BalanceCost: cost.ActualCost, APIKeyQuotaCost: cost.ActualCost, APIKeyRateLimitCost: cost.ActualCost, AccountQuotaCost: accountCost.ActualCost}
	repo := NewUsageBillingRepository(nil, db)
	ctx := context.Background()
	r, err := repo.Apply(ctx, cmd)
	require.NoError(t, err)
	require.True(t, r.Applied)
	r, err = repo.Apply(ctx, cmd)
	require.NoError(t, err)
	require.False(t, r.Applied)
	var balance, quota float64
	require.NoError(t, db.QueryRow(`SELECT balance FROM users WHERE id=1`).Scan(&balance))
	require.NoError(t, db.QueryRow(`SELECT quota_used FROM api_keys WHERE id=2`).Scan(&quota))
	require.InDelta(t, 10-cost.ActualCost, balance, 1e-12)
	require.InDelta(t, cost.ActualCost, quota, 1e-12)
	var encoded string
	require.NoError(t, db.QueryRow(`SELECT extra FROM accounts WHERE id=3`).Scan(&encoded))
	var after map[string]any
	require.NoError(t, json.Unmarshal([]byte(encoded), &after))
	require.Equal(t, daily, after["quota_daily_reset_at"])
	require.Equal(t, weekly, after["quota_weekly_reset_at"])
	for _, key := range []string{"quota_used", "quota_daily_used", "quota_weekly_used"} {
		require.InDelta(t, accountCost.ActualCost, after[key], 1e-12)
	}
}
