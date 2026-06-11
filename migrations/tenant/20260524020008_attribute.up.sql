CREATE TABLE IF NOT EXISTS attribute
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL,

    deleted     BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at  TIMESTAMPTZ NULL,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_attribute_deleted_at
        CHECK (
            (deleted = FALSE AND deleted_at IS NULL)
                OR
            (deleted = TRUE AND deleted_at IS NOT NULL)
            )
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_attribute_name_active
    ON attribute (name)
    WHERE deleted = FALSE;

CREATE TRIGGER trg_attribute_last_edited
    BEFORE UPDATE
    ON attribute
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();