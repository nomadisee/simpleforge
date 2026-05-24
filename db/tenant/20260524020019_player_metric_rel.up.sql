DROP TABLE IF EXISTS player_metric_rel CASCADE;
CREATE TABLE player_metric_rel
(
    player_id UUID NOT NULL,
    metric_id UUID NOT NULL,

    CONSTRAINT pk_player_metric_rel
        PRIMARY KEY (player_id, metric_id),

    CONSTRAINT fk_player_metric_rel_player
        FOREIGN KEY (player_id)
            REFERENCES player (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_metric_rel_metric
        FOREIGN KEY (metric_id)
            REFERENCES metric (id)
            ON DELETE CASCADE
);

INSERT INTO player_metric_rel (player_id, metric_id)
VALUES ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM metric WHERE name = 'rank')),
       ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM metric WHERE name = 'health'));