DROP TABLE IF EXISTS attribute CASCADE;
CREATE TABLE attribute
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_attribute_name UNIQUE (name)
);



CREATE TRIGGER trg_attribute_last_edited
    BEFORE UPDATE ON attribute
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
