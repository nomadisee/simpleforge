CREATE TABLE IF NOT EXISTS attribute_option
(
    id           UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    attribute_id UUID        NOT NULL,

    name         TEXT        NOT NULL,
    ordering     INT         NOT NULL,

    deleted_at   TIMESTAMPTZ NULL,
    deleted      BOOLEAN     NOT NULL DEFAULT FALSE,

    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_attribute_option_attribute_id_id
        UNIQUE (attribute_id, id),

    CONSTRAINT fk_attribute_option_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute (id)
            ON DELETE CASCADE,

    CONSTRAINT chk_attribute_option_ordering_positive
        CHECK (ordering > 0),

    CONSTRAINT chk_attribute_option_deleted_at
        CHECK (
            (deleted = FALSE AND deleted_at IS NULL)
                OR
            (deleted = TRUE AND deleted_at IS NOT NULL)
            )
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_attribute_option_name_active
    ON attribute_option (attribute_id, name)
    WHERE deleted = FALSE;

CREATE UNIQUE INDEX IF NOT EXISTS ux_attribute_option_ordering_active
    ON attribute_option (attribute_id, ordering)
    WHERE deleted = FALSE;

CREATE TRIGGER trg_attribute_option_last_edited
    BEFORE UPDATE
    ON attribute_option
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();