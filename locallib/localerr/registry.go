package localerr

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// MUTABLE FILE
//
// Add new error kinds here.
// Add new infrastructure error mappings here.
// This is the primary extension point for localerr.

// KIND & KIND -> HTTP MAPPING

const (
	KindBadRequest Kind = "bad_request"
	KindNotFound   Kind = "not_found"
	KindConflict   Kind = "conflict"
	KindInternal   Kind = "internal"
)

var definitions = map[Kind]Definition{
	KindBadRequest: {
		Status: http.StatusBadRequest,
	},
	KindNotFound: {
		Status: http.StatusNotFound,
	},
	KindConflict: {
		Status: http.StatusConflict,
	},
	KindInternal: {
		Status:         http.StatusInternalServerError,
		DefaultMessage: "something went wrong",
	},
}

// POSTGRES

const (
	PostgresUniqueViolation     = "23505"
	PostgresForeignKeyViolation = "23503"
	PostgresCheckViolation      = "23514"
)

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == PostgresUniqueViolation
}

func IsForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == PostgresForeignKeyViolation
}

func IsCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == PostgresCheckViolation
}

// NORMALIZE

func Normalize(err error) Error {
	var localErr Error
	if errors.As(err, &localErr) {
		return localErr
	}

	switch {
	case IsNoRows(err):
		return Wrap(KindNotFound, "resource not found", err)

	case IsUniqueViolation(err):
		return Wrap(KindConflict, "duplicate resource", err)

	case IsForeignKeyViolation(err):
		return Wrap(KindBadRequest, "invalid reference", err)

	case IsCheckViolation(err):
		return Wrap(KindBadRequest, "invalid request", err)

	default:
		return Internal(err)
	}
}
