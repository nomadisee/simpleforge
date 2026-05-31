DROP TABLE IF EXISTS player CASCADE;
CREATE TABLE player
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL UNIQUE,
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_player_last_edited
    BEFORE UPDATE
    ON player
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
