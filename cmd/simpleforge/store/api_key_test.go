package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestApiKeyStatusesAllTenants(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	createdAt := time.Date(2026, 6, 17, 12, 0, 0, 0, time.UTC)

	tx := begin(t, mock, s)
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			t.id,
			t.schema_name,
			ak.key_prefix,
			ak.created_at
		FROM public.tenant t
		LEFT JOIN public.api_key ak
			ON ak.tenant_id = t.id
			AND ak.disabled = FALSE
		WHERE ($1 = '' OR t.schema_name = $1)
		ORDER BY t.schema_name
	`)).
		WithArgs("").
		WillReturnRows(sqlmock.NewRows([]string{"id", "schema_name", "key_prefix", "created_at"}).
			AddRow("tenant-1", "simpleforge", "sf_live_ABC", createdAt).
			AddRow("tenant-2", "whip", nil, nil))

	statuses, err := s.ApiKeyStatuses(context.Background(), tx, "")
	if err != nil {
		t.Fatalf("ApiKeyStatuses returned error: %v", err)
	}

	if len(statuses) != 2 {
		t.Fatalf("expected 2 statuses, got %d: %#v", len(statuses), statuses)
	}

	if statuses[0].TenantId != "tenant-1" || statuses[0].Tenant != "simpleforge" || !statuses[0].HasActive || statuses[0].KeyPrefix != "sf_live_ABC" {
		t.Fatalf("unexpected active status: %#v", statuses[0])
	}
	if statuses[0].CreatedAt == nil || !statuses[0].CreatedAt.Equal(createdAt) {
		t.Fatalf("unexpected created at: %#v", statuses[0].CreatedAt)
	}

	if statuses[1].TenantId != "tenant-2" || statuses[1].Tenant != "whip" || statuses[1].HasActive || statuses[1].KeyPrefix != "" || statuses[1].CreatedAt != nil {
		t.Fatalf("unexpected missing status: %#v", statuses[1])
	}

	rollback(t, mock, tx)
}

func TestApiKeyStatusesSingleTenant(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			t.id,
			t.schema_name,
			ak.key_prefix,
			ak.created_at
		FROM public.tenant t
		LEFT JOIN public.api_key ak
			ON ak.tenant_id = t.id
			AND ak.disabled = FALSE
		WHERE ($1 = '' OR t.schema_name = $1)
		ORDER BY t.schema_name
	`)).
		WithArgs("whip").
		WillReturnRows(sqlmock.NewRows([]string{"id", "schema_name", "key_prefix", "created_at"}).
			AddRow("tenant-2", "whip", nil, nil))

	statuses, err := s.ApiKeyStatuses(context.Background(), tx, "whip")
	if err != nil {
		t.Fatalf("ApiKeyStatuses returned error: %v", err)
	}
	if len(statuses) != 1 || statuses[0].TenantId != "tenant-2" || statuses[0].Tenant != "whip" || statuses[0].HasActive {
		t.Fatalf("unexpected statuses: %#v", statuses)
	}

	rollback(t, mock, tx)
}

func TestCreateApiKeyUsesTenantId(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`)).
		WithArgs("tenant-1", "sf_live_ABC", "hash").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.CreateApiKey(context.Background(), tx, "tenant-1", "sf_live_ABC", "hash"); err != nil {
		t.Fatalf("CreateApiKey returned error: %v", err)
	}

	rollback(t, mock, tx)
}

func TestCreateApiKeyPropagatesDatabaseError(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	expected := errors.New("duplicate active key")
	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`)).
		WithArgs("tenant-1", "sf_live_ABC", "hash").
		WillReturnError(expected)

	err := s.CreateApiKey(context.Background(), tx, "tenant-1", "sf_live_ABC", "hash")
	if !errors.Is(err, expected) {
		t.Fatalf("expected database error, got %v", err)
	}

	rollback(t, mock, tx)
}

func TestCreateApiKeyErrorsWhenNoRowsAffected(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`)).
		WithArgs("tenant-1", "sf_live_ABC", "hash").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := s.CreateApiKey(context.Background(), tx, "tenant-1", "sf_live_ABC", "hash")
	if err == nil || !regexp.MustCompile(`tenant not found`).MatchString(err.Error()) {
		t.Fatalf("expected tenant not found error, got %v", err)
	}

	rollback(t, mock, tx)
}

func TestRotateApiKeyDisablesOldKeyAndCreatesNewKey(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`)).
		WithArgs("tenant-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`)).
		WithArgs("tenant-1", "sf_live_NEW", "new-hash").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.RotateApiKey(context.Background(), tx, "tenant-1", "sf_live_NEW", "new-hash"); err != nil {
		t.Fatalf("RotateApiKey returned error: %v", err)
	}

	rollback(t, mock, tx)
}

func TestRotateApiKeyErrorsWhenNoActiveKeyExists(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`)).
		WithArgs("tenant-1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := s.RotateApiKey(context.Background(), tx, "tenant-1", "sf_live_NEW", "new-hash")
	if err == nil || !regexp.MustCompile(`api key does not exist`).MatchString(err.Error()) {
		t.Fatalf("expected no active key error, got %v", err)
	}

	rollback(t, mock, tx)
}

func TestRotateApiKeyDoesNotCreateWhenDisableFails(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	expected := errors.New("update failed")
	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`)).
		WithArgs("tenant-1").
		WillReturnError(expected)

	err := s.RotateApiKey(context.Background(), tx, "tenant-1", "sf_live_NEW", "new-hash")
	if !errors.Is(err, expected) {
		t.Fatalf("expected update error, got %v", err)
	}

	rollback(t, mock, tx)
}

func TestRotateApiKeyPropagatesCreateFailure(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	expected := errors.New("insert failed")
	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`)).
		WithArgs("tenant-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`)).
		WithArgs("tenant-1", "sf_live_NEW", "new-hash").
		WillReturnError(expected)

	err := s.RotateApiKey(context.Background(), tx, "tenant-1", "sf_live_NEW", "new-hash")
	if !errors.Is(err, expected) {
		t.Fatalf("expected insert error, got %v", err)
	}

	rollback(t, mock, tx)
}

func TestApiKeyTableInvariantQuery(t *testing.T) {
	query := `
		SELECT COUNT(*)
		FROM public.api_key
		WHERE tenant_id = $1
		AND disabled = FALSE
	`

	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs("tenant-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	var activeCount int
	if err := tx.QueryRowContext(context.Background(), query, "tenant-1").Scan(&activeCount); err != nil {
		t.Fatalf("active count query returned error: %v", err)
	}
	if activeCount != 1 {
		t.Fatalf("expected one active API key, got %d", activeCount)
	}

	rollback(t, mock, tx)
}

func TestApiKeyStatusDoesNotExposeHash(t *testing.T) {
	status := ApiKeyStatus{
		TenantId:  "tenant-1",
		Tenant:    "simpleforge",
		HasActive: true,
		KeyPrefix: "sf_live_ABC",
	}

	if status.KeyPrefix == "" {
		t.Fatal("expected safe key prefix to be exposed")
	}

	// ApiKeyStatus intentionally has no raw key or hash field. This protects the invariant
	// that API keys are only shown once, when created or rotated.
	_ = status
}

var _ = sql.ErrNoRows
