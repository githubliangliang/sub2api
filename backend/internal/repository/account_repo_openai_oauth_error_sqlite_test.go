//go:build unit

package repository

import (
	"context"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAccountRepository_SetOpenAIOAuthErrorIfCredentialsUnchanged_SQLiteCAS(t *testing.T) {
	ctx := context.Background()
	db := newPGCompatSQLiteDB(t)
	require.NoError(t, ApplyMigrations(ctx, db))
	require.NoError(t, EnsureSQLiteAuxTables(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { _ = client.Close() })
	repo := newAccountRepositoryWithSQL(client, db, nil)

	_, err := db.Exec(`INSERT INTO proxies (id, name, protocol, host, port, status) VALUES (17, 'p1', 'http', '127.0.0.1', 8080, 'active')`)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO accounts (id, name, platform, type, status, schedulable, credentials, proxy_id) VALUES
		(42, 'openai-match', 'openai', 'oauth', 'active', 1, '{"access_token":"observed","refresh_token":"rt-1"}', 17),
		(43, 'openai-no-proxy', 'openai', 'oauth', 'active', 1, '{"access_token":"observed-null","refresh_token":"rt-2"}', NULL),
		(44, 'openai-sql-path', 'openai', 'oauth', 'active', 1, '{"access_token":"observed-sql","refresh_token":"rt-3"}', 17),
		(45, 'openai-rollback', 'openai', 'oauth', 'active', 1, '{"access_token":"observed-rb","refresh_token":"rt-4"}', NULL)`)
	require.NoError(t, err)

	proxyID := int64(17)
	wrongProxyID := int64(99)

	// 1. Mismatched credentials must be a no-op.
	applied, err := repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 42,
		map[string]any{"access_token": "stale", "refresh_token": "rt-1"}, &proxyID, "Token revoked (401)")
	require.NoError(t, err)
	require.False(t, applied)

	// 2. Mismatched proxy_id must be a no-op.
	applied, err = repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 42,
		map[string]any{"access_token": "observed", "refresh_token": "rt-1"}, &wrongProxyID, "Token revoked (401)")
	require.NoError(t, err)
	require.False(t, applied)

	var outboxCount int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM scheduler_outbox WHERE account_id = 42`).Scan(&outboxCount))
	require.Equal(t, 0, outboxCount)

	// 3. Matching credentials (different key order) and proxy_id succeeds via Ent+SQLite transaction.
	applied, err = repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 42,
		map[string]any{"refresh_token": "rt-1", "access_token": "observed"}, &proxyID, "Token revoked (401)")
	require.NoError(t, err)
	require.True(t, applied)

	var status, errorMsg string
	var schedulable bool
	require.NoError(t, db.QueryRow(`SELECT status, error_message, schedulable FROM accounts WHERE id = 42`).Scan(&status, &errorMsg, &schedulable))
	require.Equal(t, service.StatusError, status)
	require.Equal(t, "Token revoked (401)", errorMsg)
	require.False(t, schedulable)

	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM scheduler_outbox WHERE account_id = 42 AND event_type = ?`, service.SchedulerOutboxEventAccountChanged).Scan(&outboxCount))
	require.Equal(t, 1, outboxCount)

	// 4. Already errored account must not match status = active again.
	applied, err = repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 42,
		map[string]any{"access_token": "observed", "refresh_token": "rt-1"}, &proxyID, "Token revoked again")
	require.NoError(t, err)
	require.False(t, applied)

	// 5. NULL proxy_id matches NULL.
	applied, err = repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 43,
		map[string]any{"access_token": "observed-null", "refresh_token": "rt-2"}, nil, "Token revoked null proxy")
	require.NoError(t, err)
	require.True(t, applied)
	require.NoError(t, db.QueryRow(`SELECT status, schedulable FROM accounts WHERE id = 43`).Scan(&status, &schedulable))
	require.Equal(t, service.StatusError, status)
	require.False(t, schedulable)

	// 6. Raw SQLite *sql.DB fallback path (r.client == nil) also succeeds atomically.
	sqlOnlyRepo := newAccountRepositoryWithSQL(nil, db, nil)
	applied, err = sqlOnlyRepo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 44,
		map[string]any{"access_token": "observed-sql", "refresh_token": "rt-3"}, &proxyID, "Token revoked sql path")
	require.NoError(t, err)
	require.True(t, applied)
	require.NoError(t, db.QueryRow(`SELECT status, error_message, schedulable FROM accounts WHERE id = 44`).Scan(&status, &errorMsg, &schedulable))
	require.Equal(t, service.StatusError, status)
	require.Equal(t, "Token revoked sql path", errorMsg)
	require.False(t, schedulable)
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM scheduler_outbox WHERE account_id = 44 AND event_type = ?`, service.SchedulerOutboxEventAccountChanged).Scan(&outboxCount))
	require.Equal(t, 1, outboxCount)

	// 7. Outbox failure rolls back the status update atomically.
	_, err = db.Exec(`CREATE TRIGGER fail_openai_error_outbox BEFORE INSERT ON scheduler_outbox BEGIN SELECT RAISE(ABORT, 'outbox failure'); END`)
	require.NoError(t, err)
	applied, err = repo.SetOpenAIOAuthErrorIfCredentialsUnchanged(ctx, 45,
		map[string]any{"access_token": "observed-rb", "refresh_token": "rt-4"}, nil, "Should roll back")
	require.Error(t, err)
	require.False(t, applied)
	require.NoError(t, db.QueryRow(`SELECT status, schedulable FROM accounts WHERE id = 45`).Scan(&status, &schedulable))
	require.Equal(t, service.StatusActive, status)
	require.True(t, schedulable)
}
