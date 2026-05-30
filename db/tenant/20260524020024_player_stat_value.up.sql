DROP TABLE IF EXISTS player_stat_value CASCADE;
CREATE TABLE player_stat_value
(
    player_id UUID    NOT NULL,
    stat_id   UUID    NOT NULL,
    value     NUMERIC NOT NULL,


    CONSTRAINT pk_player_stat_value PRIMARY KEY (player_id, stat_id),

    CONSTRAINT fk_player_id
        FOREIGN KEY (player_id)
            REFERENCES player (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_stat_id
        FOREIGN KEY (stat_id)
            REFERENCES stat (id)
            ON DELETE CASCADE
);


DROP FUNCTION IF EXISTS validate_player_stat_value();
CREATE FUNCTION validate_player_stat_value()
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

    IF NEW.value < stat_min_value OR NEW.value > stat_max_value THEN
        RAISE EXCEPTION
            'player_stat_value.value % must be between % and % for stat_id %',
            NEW.value, stat_min_value, stat_max_value, NEW.stat_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_validate_player_stat_value
    ON player_stat_value;
CREATE TRIGGER trg_validate_player_stat_value
    BEFORE INSERT OR UPDATE OF stat_id, value
    ON player_stat_value
    FOR EACH ROW
EXECUTE FUNCTION validate_player_stat_value();

INSERT INTO player_stat_value (player_id, stat_id, value)
VALUES ((SELECT id FROM player WHERE name = 'Z'),
        (SELECT id FROM stat WHERE name = 'health'),
        200),
       ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM stat WHERE name = 'health'),
        10);
