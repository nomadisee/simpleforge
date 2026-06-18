package localendpoint

import (
	"context"
	"simpleforge/locallib/localdb"
)

func CheckApiKey(ctx context.Context, db *localdb.DB, tenantSchema string, bearerApiKey string) (bool, error) {
	query := `
	WITH matched_key AS (
    		SELECT ak.id
    		FROM public.api_key ak
    		JOIN public.tenant t
        		ON t.id = ak.tenant_id
    		WHERE t.schema_name = $1
      		AND ak.disabled = FALSE
      		AND ak.key_hash = encode(public.digest($2::text, 'sha256'::text), 'hex')
    		LIMIT 1
		),
		updated_key AS (
    		UPDATE public.api_key ak
    		SET last_used_at = NOW()
    		FROM matched_key mk
    		WHERE ak.id = mk.id
			AND (
    			ak.last_used_at IS NULL
    			OR ak.last_used_at < NOW() - INTERVAL '5 minutes'
			)
    		RETURNING ak.id
		)
		SELECT EXISTS (
    		SELECT 1
    		FROM matched_key
		) AS matched;
	`

	matched, err := localdb.QueryOne(ctx, db, query, localdb.OneScanner[bool], tenantSchema, bearerApiKey)
	if err != nil {
		return false, err
	}

	return matched, nil
}
