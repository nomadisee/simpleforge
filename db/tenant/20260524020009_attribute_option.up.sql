CREATE TABLE attribute_option
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attribute_id UUID NOT NULL,
    name         TEXT NOT NULL,
    ordering     INT  NOT NULL,
    is_default   BOOL NOT NULL DEFAULT FALSE,

    CONSTRAINT fk_attribute_option_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute(id)
            ON DELETE CASCADE,

    CONSTRAINT uq_attribute_option_attribute_id_id
        UNIQUE (attribute_id, id),

    CONSTRAINT uq_attribute_option_name
        UNIQUE (attribute_id, name),

    CONSTRAINT uq_attribute_option_ordering
        UNIQUE (attribute_id, ordering),

    CONSTRAINT chk_attribute_option_ordering_positive
        CHECK (ordering > 0)
);

CREATE UNIQUE INDEX uq_attribute_option_one_default
    ON attribute_option(attribute_id)
    WHERE is_default = TRUE;
