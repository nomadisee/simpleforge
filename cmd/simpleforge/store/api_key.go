package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type ApiKeyStatus struct {
	TenantId  string
	Tenant    string
	HasActive bool
	KeyPrefix string
	CreatedAt *time.Time
}

func (s *Store) ApiKeyStatuses(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) ([]ApiKeyStatus, error) {
	query := `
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
	`

	rows, err := tx.QueryContext(ctx, query, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	statuses := make([]ApiKeyStatus, 0)

	for rows.Next() {
		var status ApiKeyStatus
		var keyPrefix sql.NullString
		var createdAt sql.NullTime

		if err := rows.Scan(
			&status.TenantId,
			&status.Tenant,
			&keyPrefix,
			&createdAt,
		); err != nil {
			return nil, err
		}

		status.HasActive = keyPrefix.Valid
		if keyPrefix.Valid {
			status.KeyPrefix = keyPrefix.String
		}
		if createdAt.Valid {
			created := createdAt.Time
			status.CreatedAt = &created
		}

		statuses = append(statuses, status)
	}

	return statuses, rows.Err()
}

func (s *Store) CreateApiKey(
	ctx context.Context,
	tx *sql.Tx,
	tenantId string,
	keyPrefix string,
	keyHash string,
) error {
	result, err := tx.ExecContext(ctx, `
		INSERT INTO public.api_key (
			tenant_id,
			key_prefix,
			key_hash
		)
		VALUES ($1, $2, $3)
	`, tenantId, keyPrefix, keyHash)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("tenant not found: %s", tenantId)
	}

	return nil
}

func (s *Store) RotateApiKey(
	ctx context.Context,
	tx *sql.Tx,
	tenantId string,
	keyPrefix string,
	keyHash string,
) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`, tenantId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("api key does not exist for tenant id: %s", tenantId)
	}

	return s.CreateApiKey(ctx, tx, tenantId, keyPrefix, keyHash)
}

func (s *Store) DisableApiKey(
	ctx context.Context,
	tx *sql.Tx,
	tenantId string,
) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE public.api_key
		SET
			disabled = TRUE,
			disabled_at = NOW()
		WHERE tenant_id = $1
		AND disabled = FALSE
	`, tenantId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("api key does not exist for tenant id: %s", tenantId)
	}

	return nil
}
