//go:build unit

package repository

import (
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

func TestIntake028S12_UserListOrderSupportsUsageSortKeys(t *testing.T) {
	sel := entsql.Dialect(dialect.SQLite).Select("id").From(entsql.Table("users"))
	for _, fn := range userListOrder(pagination.PaginationParams{SortBy: "usage_total", SortOrder: "desc"}) {
		fn(sel)
	}
	query, _ := sel.Query()
	require.Contains(t, query, "usage_logs", "usage_total sort key should join/aggregate usage_logs instead of falling back to users.id")
}

func TestIntake028S12_ControlBalanceSortUsesBalanceColumn(t *testing.T) {
	sel := entsql.Dialect(dialect.SQLite).Select("id").From(entsql.Table("users"))
	for _, fn := range userListOrder(pagination.PaginationParams{SortBy: "balance", SortOrder: "desc"}) {
		fn(sel)
	}
	query, _ := sel.Query()
	require.Contains(t, query, "`balance` DESC")
}
