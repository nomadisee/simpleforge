DROP TABLE IF EXISTS player_stat_event CASCADE;
CREATE TABLE player_stat_event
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
            ON DELETE CASCADE

);

CREATE INDEX player_stat_event_player_stat_idx
    ON player_stat_event(player_id, stat_id);

DROP FUNCTION IF EXISTS validate_player_stat_event();
CREATE FUNCTION validate_player_stat_event()
    RETURNS trigger AS
$$
DECLARE
    stat_min_value NUMERIC;
    stat_max_value NUMERIC;
BEGIN
    SELECT min_value, max_value
    INTO stat_min_value, stat_max_value
    FROM stat
    WHERE id = NEW.stat_id;

    IF stat_min_value IS NOT NULL AND NEW.value < stat_min_value THEN
        RAISE EXCEPTION
            'player_stat_event.value % must be >= % for stat_id %',
            NEW.value, stat_min_value, NEW.stat_id;
    END IF;

    IF stat_max_value IS NOT NULL AND NEW.value > stat_max_value THEN
        RAISE EXCEPTION
            'player_stat_event.value % must be <= % for stat_id %',
            NEW.value, stat_max_value, NEW.stat_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_validate_player_stat_event
    BEFORE INSERT OR UPDATE OF stat_id, value
    ON player_stat_event
    FOR EACH ROW
EXECUTE FUNCTION validate_player_stat_event();

CREATE TRIGGER trg_player_stat_event_last_edited
    BEFORE UPDATE
    ON player_stat_event
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
