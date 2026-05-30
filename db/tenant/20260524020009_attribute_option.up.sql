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

INSERT INTO attribute_option (attribute_id, name, ordering, is_default)
VALUES ((SELECT a.id FROM attribute a WHERE a.name = 'ranks'), 'diamond', 1, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'ranks'), 'platinum', 2, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'ranks'), 'gold', 3, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'ranks'), 'silver', 4, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'ranks'), 'bronze', 5, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'ranks' LIMIT 1), 'unranked', 6, TRUE);

INSERT INTO attribute_option (attribute_id, name, ordering, is_default)
VALUES ((SELECT a.id FROM attribute a WHERE a.name = 'locations'), 'US', 1, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'locations'), 'UK', 2, FALSE),
       ((SELECT a.id FROM attribute a WHERE a.name = 'locations'), 'JP', 3, FALSE);
