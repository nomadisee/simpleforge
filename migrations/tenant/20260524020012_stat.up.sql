DROP TABLE IF EXISTS stat CASCADE;
CREATE TABLE stat
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    min_value  NUMERIC,
    max_value  NUMERIC,
    deleted_at TIMESTAMPTZ NULL,
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_stat_name UNIQUE (name)
);

CREATE TRIGGER trg_stat_last_edited
    BEFORE UPDATE ON stat
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
