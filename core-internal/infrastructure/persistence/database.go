package core_persistence

import (
	"context"
	"database/sql"

	"gorm.io/gorm"
)

type DatabaseInfra interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*gorm.DB, error)
	// BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error)
	// Query(ctx context.Context, queryString string, params []interface{}) (pgx.Rows, error)
	// TotalItems(totalItems *string, ctx context.Context, queryString string, params []interface{}) error
}
