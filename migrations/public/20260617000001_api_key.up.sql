CREATE TABLE IF NOT EXISTS public.api_key
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID        NOT NULL,

    key_prefix   TEXT        NOT NULL,
    key_hash     TEXT        NOT NULL,

    disabled     BOOLEAN     NOT NULL DEFAULT FALSE,
    disabled_at  TIMESTAMPTZ NULL,

    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ NULL,

    CONSTRAINT fk_api_key_tenant
        FOREIGN KEY (tenant_id)
            REFERENCES public.tenant (id),

    CONSTRAINT ck_api_key_prefix_not_blank CHECK (key_prefix <> ''),
    CONSTRAINT ck_api_key_hash_not_blank CHECK (key_hash <> ''),
    CONSTRAINT ck_api_key_disabled_at CHECK (
        (disabled = FALSE AND disabled_at IS NULL)
            OR
        (disabled = TRUE)
        )
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_api_key_key_prefix
    ON public.api_key (key_prefix);

CREATE UNIQUE INDEX IF NOT EXISTS ux_api_key_key_hash
    ON public.api_key (key_hash);

CREATE UNIQUE INDEX IF NOT EXISTS ux_api_key_one_active_per_tenant
    ON public.api_key (tenant_id)
    WHERE disabled = FALSE;

CREATE INDEX IF NOT EXISTS ix_api_key_active_key_hash
    ON public.api_key (key_hash)
    WHERE disabled = FALSE;

CREATE INDEX IF NOT EXISTS ix_api_key_tenant_id
    ON public.api_key (tenant_id);