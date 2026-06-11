CREATE TABLE IF NOT EXISTS player_stat_event
(
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    player_id   UUID        NOT NULL,
    stat_id     UUID        NOT NULL,
    value       NUMERIC     NOT NULL,
    deleted     BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at  TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_player_stat_event
        PRIMARY KEY (id),

    CONSTRAINT fk_player_stat_event_player
        FOREIGN KEY (player_id)
            REFERENCES player (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_stat_event_stat
        FOREIGN KEY (stat_id)
            REFERENCES stat (id)
            ON DELETE CASCADE,

    CONSTRAINT chk_player_stat_event_deleted_at
        CHECK (
            (deleted = FALSE AND deleted_at IS NULL)
                OR
            (deleted = TRUE AND deleted_at IS NOT NULL)
            )

);

CREATE INDEX IF NOT EXISTS player_stat_event_player_stat_idx
    ON player_stat_event (player_id, stat_id);

DROP TRIGGER IF EXISTS trg_validate_player_stat_event
    ON player_stat_event;

DROP FUNCTION IF EXISTS validate_player_stat_event();

CREATE FUNCTION validate_player_stat_event()
    RETURNS TRIGGER
    SET search_path FROM CURRENT
AS
$$
DECLARE
    stat_min_value NUMERIC;
    stat_max_value NUMERIC;
BEGIN
    SELECT s.min_value, s.max_value
    INTO stat_min_value, stat_max_value
    FROM stat s
    WHERE s.id = NEW.stat_id
      AND s.deleted = FALSE;

    IF stat_min_value IS NULL OR stat_max_value IS NULL THEN
        RAISE EXCEPTION 'stat does not exist or is deleted: %', NEW.stat_id;
    END IF;

    IF NEW.value < stat_min_value THEN
        RAISE EXCEPTION 'player_stat_event value % is below stat min_value %',
            NEW.value,
            stat_min_value;
    END IF;

    IF NEW.value > stat_max_value THEN
        RAISE EXCEPTION 'player_stat_event value % is above stat max_value %',
            NEW.value,
            stat_max_value;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_validate_player_stat_event
    BEFORE INSERT OR UPDATE
    ON player_stat_event
    FOR EACH ROW
EXECUTE FUNCTION validate_player_stat_event();

CREATE TRIGGER trg_player_stat_event_last_edited
    BEFORE UPDATE
    ON player_stat_event
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();