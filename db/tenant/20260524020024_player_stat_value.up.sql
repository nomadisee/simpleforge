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
            ON DELETE CASCADE,

    CHECK (
        value >= (SELECT min_value
                  FROM stat
                  WHERE id = stat_id)
            AND
        value <= (SELECT max_value
                  FROM stat
                  WHERE id = stat_id)
        )

);

INSERT INTO player_stat_value (player_id, stat_id, value)
VALUES ((SELECT id FROM player WHERE name = 'Z'),
        (SELECT id FROM stat WHERE name = 'hp'),
        200),
       ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM stat WHERE name = 'hp'),
        10);
