package localerr

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresErrorClassifiers(t *testing.T) {
	tests := []struct {
		name string
		err  error
		fn   func(error) bool
	}{
		{"unique", &pgconn.PgError{Code: PostgresUniqueViolation}, IsUniqueViolation},
		{"foreign key", &pgconn.PgError{Code: PostgresForeignKeyViolation}, IsForeignKeyViolation},
		{"check", &pgconn.PgError{Code: PostgresCheckViolation}, IsCheckViolation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.fn(tt.err) {
				t.Fatalf("classifier returned false for %v", tt.err)
			}
		})
	}
}

func TestNormalizeMapsPostgresConstraintErrorsToClientSafeKinds(t *testing.T) {
	tests := []struct {
		name string
		err  error
		kind Kind
		msg  string
	}{
		{"unique", &pgconn.PgError{Code: PostgresUniqueViolation}, KindConflict, "duplicate resource"},
		{"foreign key", &pgconn.PgError{Code: PostgresForeignKeyViolation}, KindBadRequest, "invalid reference"},
		{"check", &pgconn.PgError{Code: PostgresCheckViolation}, KindBadRequest, "invalid request"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Normalize(tt.err)
			if got.Kind != tt.kind || got.Message != tt.msg {
				t.Fatalf("Normalize() = (%v,%q), want (%v,%q)", got.Kind, got.Message, tt.kind, tt.msg)
			}
		})
	}
}
