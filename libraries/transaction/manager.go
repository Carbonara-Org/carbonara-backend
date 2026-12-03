package transaction

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is an interface that represents the common methods for executing queries.
// Both *pgxpool.Pool and pgx.Tx implement this interface.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Manager defines the interface for executing operations within a database transaction.
type Manager interface {
	// RunInTransaction executes the provided function within a transaction.
	// If the function returns an error, the transaction is rolled back.
	// If the function returns nil, the transaction is committed.
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type txKey struct{}

// InjectTx injects a pgx.Tx into the context.
func InjectTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// ExtractTx retrieves a pgx.Tx from the context if it exists.
func ExtractTx(ctx context.Context) pgx.Tx {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return nil
}

type pgxManager struct {
	pool *pgxpool.Pool
}

// NewManager creates a new transaction Manager using the provided pgxpool.
func NewManager(pool *pgxpool.Pool) Manager {
	return &pgxManager{
		pool: pool,
	}
}

func (m *pgxManager) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// If there's already a transaction in the context, just use it (nested call)
	if ExtractTx(ctx) != nil {
		return fn(ctx)
	}

	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	txCtx := InjectTx(ctx, tx)

	if err := fn(txCtx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
