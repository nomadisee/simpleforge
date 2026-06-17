package db

import (
	"context"
	"simpleforge/locallib/localdb"
)

type ApiKeyRetrievalModel struct {
	Matched bool `db:"matched"`
}

type ApiKeyDb struct {
	Db *localdb.DB
}

func NewApiKeyDb(db *localdb.DB) ApiKeyDb {
	return ApiKeyDb{Db: db}
}

func (d ApiKeyDb) CheckApiKey(ctx context.Context, tenantSchema string) (bool, error) {
	query := `
	WITH matched_key AS (
    		SELECT ak.id
    		FROM public.api_key ak
    		JOIN public.tenant t
        		ON t.id = ak.tenant_id
    		WHERE t.schema_name = $1
      		AND ak.disabled = FALSE
      		AND ak.key_hash = encode(digest($2, 'sha256'), 'hex')
    		LIMIT 1
		),
		updated_key AS (
    		UPDATE public.api_key ak
    		SET last_used_at = NOW()
    		FROM matched_key mk
    		WHERE ak.id = mk.id
    		RETURNING ak.id
		)
		SELECT EXISTS (
    		SELECT 1
    		FROM updated_key
		) AS matched;
	`

	model, err := localdb.QueryOne(ctx, d.Db, query, localdb.StructScanner[ApiKeyRetrievalModel], tenantSchema)
	if err != nil {
		return false, err
	}

	return model.Matched, nil
}
