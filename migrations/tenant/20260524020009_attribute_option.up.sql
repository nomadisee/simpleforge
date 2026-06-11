DROP TABLE IF EXISTS attribute_option CASCADE;
CREATE TABLE attribute_option
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attribute_id UUID NOT NULL,
    name         TEXT NOT NULL,
    ordering     INT  NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_attribute_option_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute(id)
            ON DELETE CASCADE,

    CONSTRAINT uq_attribute_option_attribute_id_id
        UNIQUE (attribute_id, id),

    CONSTRAINT uq_attribute_option_name
        UNIQUE (attribute_id, name),

    CONSTRAINT uq_attribute_option_ordering
        UNIQUE (attribute_id, ordering),

    CONSTRAINT chk_attribute_option_ordering_positive
        CHECK (ordering > 0)
);

CREATE TRIGGER trg_attribute_option_last_edited
    BEFORE UPDATE ON attribute_option
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
