package errors

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	// Integrity
	PgUniqueViolation     = "23505"
	PgForeignKeyViolation = "23503"
	PgNotNullViolation    = "23502"
	PgCheckViolation      = "23514"

	// Transactions
	PgSerializationFailure = "40001"
	PgDeadlockDetected     = "40P01"
)

var (
	ErrConflict         = errors.New("resource sudah ada")
	ErrInvalidInput     = errors.New("input tidak valid")
	ErrInvalidReference = errors.New("referensi tidak valid")
	ErrRetryable        = errors.New("ulangi transaksi")
)

var (
	pgErrorBadRequestMessage = "Data permintaan tidak valid"
	pgRequiredMessage        = "Field wajib %s belum diisi"
	pgUniqueMessage          = "Nilai untuk field %s sudah ada (harus unik)"
)

// DatabaseError creates a 500 error for database failures.
func DatabaseError(_ string, err error) *AppError {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case PgForeignKeyViolation, PgCheckViolation:
			return New(ErrorTypeDatabase, http.StatusBadRequest, pgErrorBadRequestMessage, pgErr)
		case PgUniqueViolation:
			return New(ErrorTypeDatabase, http.StatusBadRequest, fmt.Sprintf(pgUniqueMessage, pgErr.ConstraintName), pgErr)
		case PgNotNullViolation:
			return New(ErrorTypeDatabase, http.StatusBadRequest, fmt.Sprintf(pgRequiredMessage, pgErr.ConstraintName), pgErr)
		default:
			return New(ErrorTypeDatabase, http.StatusInternalServerError, "Terjadi kesalahan server internal", pgErr)
		}
	}

	return New(ErrorTypeDatabase, http.StatusInternalServerError, "Terjadi kesalahan server internal", err).
		WithErrorCode("DATABASE_ERROR")
}
