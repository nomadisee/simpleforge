CREATE TABLE player_attribute_value
(
    player_id           UUID NOT NULL,
    attribute_id        UUID NOT NULL,
    attribute_option_id UUID NULL,

    CONSTRAINT pk_player_attribute_value
        PRIMARY KEY (player_id, attribute_id),

    CONSTRAINT fk_player_attribute_value_player
        FOREIGN KEY (player_id)
            REFERENCES player(id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_attribute_value_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute(id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_attribute_value_attribute_option
        FOREIGN KEY (attribute_id, attribute_option_id)
            REFERENCES attribute_option(attribute_id, id)
            ON DELETE CASCADE
);

INSERT INTO player_attribute_value (player_id, attribute_id)
VALUES ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM attribute WHERE name = 'ranks' LIMIT 1)),
       ((SELECT id FROM player WHERE name = 'E'),
        (SELECT id FROM attribute WHERE name = 'locations' LIMIT 1));