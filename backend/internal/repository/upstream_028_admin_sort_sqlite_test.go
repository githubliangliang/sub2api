package repository

import (
	"context"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUpstream028UserUsageSortSQLite(t *testing.T) {
	ctx := context.Background()
	db := openUsageStatsSQLite(t)
	require.NoError(t, EnsureSQLiteAuxTables(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { _ = client.Close() })
	repo := newUserRepositoryWithSQL(client, db)
	for _, email := range []string{"high@example.com", "mixed@example.com", "none@example.com"} {
		u := &service.User{Email: email, Username: email, PasswordHash: "hash", Role: service.RoleUser, Status: service.StatusActive}
		require.NoError(t, repo.Create(ctx, u))
	}
	now := time.Now()
	today := timezone.Today()
	_, err := db.ExecContext(ctx, `
		INSERT INTO groups (id, name, platform) VALUES (40, 'openai-group', 'openai'), (41, 'composite-group', 'composite');
		INSERT INTO accounts (id, name, platform, type, credentials) VALUES (30, 'grok-account', 'grok', 'apikey', '{}');
		INSERT INTO usage_logs (user_id, api_key_id, account_id, group_id, request_id, model, actual_cost, created_at)
		VALUES
			(1, 20, 30, 40, 'high-openai', 'test', 11.0, ?),
			(2, 20, 30, 41, 'mixed-grok', 'test', 6.0, ?),
			(2, 20, 30, 40, 'mixed-openai', 'test', 2.0, ?),
			(3, 20, 30, 40, 'old', 'test', 999.0, ?),
			(3, 20, 30, 40, 'failure', 'test', 0.0, ?)`,
		now.AddDate(0, 0, -2), today.Add(time.Second), today.Add(time.Second), now.AddDate(0, 0, -40), today.Add(time.Second))
	require.NoError(t, err)

	for _, tc := range []struct {
		key, order string
		page       int
		id         int64
	}{
		{"usage_total", "desc", 1, 1},
		{"usage_total", "desc", 2, 2},
		{"usage_total", "asc", 1, 3},
		{"usage_openai_today", "desc", 1, 2},
		{"usage_grok_today", "desc", 1, 2},
		{"usage_grok_today", "desc", 2, 3},
	} {
		t.Run(tc.key+"/"+tc.order, func(t *testing.T) {
			rows, page, err := repo.ListWithFilters(ctx, pagination.PaginationParams{Page: tc.page, PageSize: 1, SortBy: tc.key, SortOrder: tc.order}, service.UserListFilters{})
			require.NoError(t, err)
			require.Len(t, rows, 1)
			require.Equal(t, tc.id, rows[0].ID)
			require.EqualValues(t, 3, page.Total)
		})
	}
}

func TestUpstream028ProxyHostSearchSQLite(t *testing.T) {
	repo, _ := newProxyStabilitySQLiteRepo(t)
	ctx := context.Background()
	for _, p := range []service.Proxy{
		{Name: "managed", Host: "relay.Example.org", Port: 8080, Protocol: "http", Status: service.StatusActive},
		{Name: "fallback", Host: "2001:db8::7", Port: 8080, Protocol: "http", Status: service.StatusActive},
	} {
		require.NoError(t, repo.Create(ctx, &p))
	}
	params := pagination.PaginationParams{Page: 1, PageSize: 10}
	rows, page, err := repo.ListWithFilters(ctx, params, "http", service.StatusActive, "eXamPle.org")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "managed", rows[0].Name)
	require.EqualValues(t, 1, page.Total)
	withAccounts, _, err := repo.ListWithFiltersAndAccountCount(ctx, params, "http", service.StatusActive, "DB8::")
	require.NoError(t, err)
	require.Len(t, withAccounts, 1)
	require.Equal(t, "fallback", withAccounts[0].Name)
}
