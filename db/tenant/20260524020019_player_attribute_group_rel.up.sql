DROP TABLE IF EXISTS player_attribute_group_rel CASCADE;
CREATE TABLE player_metric_rel
(
    player_id UUID NOT NULL,
    attribute_group_id UUID NOT NULL,

    CONSTRAINT pk_player_attribute_group_rel
        PRIMARY KEY (player_id, attribute_group_id),

    CONSTRAINT fk_player_id
        FOREIGN KEY (player_id)
            REFERENCES player (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_attribute_group_id
        FOREIGN KEY (attribute_group_id)
            REFERENCES attribute_group (id)
            ON DELETE CASCADE
);

INSERT INTO player_metric_rel (player_id, attribute_group_id)
VALUES ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM attribute_group WHERE name = 'rank' LIMIT 1)),
       ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM attribute_group WHERE name = 'health' LIMIT 1));