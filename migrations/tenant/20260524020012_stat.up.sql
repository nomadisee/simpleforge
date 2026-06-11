CREATE TABLE IF NOT EXISTS stat
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL,
    min_value   NUMERIC,
    max_value   NUMERIC,

    deleted_at  TIMESTAMPTZ NULL,
    deleted     BOOLEAN     NOT NULL DEFAULT FALSE,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_stat_value_range
        CHECK (min_value IS NULL OR max_value IS NULL OR min_value <= max_value),

    CONSTRAINT chk_stat_deleted_at
        CHECK (
            (deleted = FALSE AND deleted_at IS NULL)
                OR
            (deleted = TRUE AND deleted_at IS NOT NULL)
            )
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_stat_name_active
    ON stat (name)
    WHERE deleted = FALSE;

CREATE TRIGGER trg_stat_last_edited
    BEFORE UPDATE
    ON stat
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();