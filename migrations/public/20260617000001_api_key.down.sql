DROP INDEX IF EXISTS public.ix_api_key_tenant_id;
DROP INDEX IF EXISTS public.ix_api_key_active_key_hash;
DROP INDEX IF EXISTS public.ux_api_key_one_active_per_tenant;
DROP INDEX IF EXISTS public.ux_api_key_key_hash;
DROP INDEX IF EXISTS public.ux_api_key_key_prefix;

DROP TABLE IF EXISTS public.api_key;