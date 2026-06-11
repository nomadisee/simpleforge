CREATE TABLE IF NOT EXISTS player_attribute_value
(
    player_id           UUID        NOT NULL,
    attribute_id        UUID        NOT NULL,
    attribute_option_id UUID        NULL,
    deleted             BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at          TIMESTAMPTZ NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_player_attribute_value
        PRIMARY KEY (player_id, attribute_id),

    CONSTRAINT fk_player_attribute_value_player
        FOREIGN KEY (player_id)
            REFERENCES player (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_attribute_value_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_player_attribute_value_attribute_option
        FOREIGN KEY (attribute_id, attribute_option_id)
            REFERENCES attribute_option (attribute_id, id)
            ON DELETE CASCADE,

    CONSTRAINT chk_player_attribute_value_deleted_at
        CHECK (
            (deleted = FALSE AND deleted_at IS NULL)
                OR
            (deleted = TRUE AND deleted_at IS NOT NULL)
            )
);

CREATE TRIGGER trg_player_attribute_value_last_edited
    BEFORE UPDATE
    ON player_attribute_value
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_edited();
