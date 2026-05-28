DROP TABLE IF EXISTS metric_group_attribute_rel CASCADE;
CREATE TABLE metric_group_attribute_rel
(
    metric_group_id UUID NOT NULL,
    attribute_id    UUID  NOT NULL,
    ordering        INT  NOT NULL,

    CONSTRAINT pk_metric_group_attribute_rel
        PRIMARY KEY (metric_group_id, attribute_id),

    CONSTRAINT uq_metric_group_attribute_rel_ordering
        UNIQUE (metric_group_id, ordering),

    CONSTRAINT chk_metric_group_attribute_rel_ordering_positive
        CHECK (ordering > 0),

    CONSTRAINT fk_metric_group_attribute_rel_group
        FOREIGN KEY (metric_group_id)
            REFERENCES metric_group (id)
            ON DELETE CASCADE,

    CONSTRAINT fk_metric_group_attribute_rel_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute (id)
            ON DELETE CASCADE
);

INSERT INTO metric_group_attribute_rel (metric_group_id, attribute_id, ordering)
VALUES ((SELECT id FROM metric_group WHERE name = 'rank'),
        (SELECT id FROM attribute WHERE name = 'diamond'),
        1),
       ((SELECT id FROM metric_group WHERE name = 'rank'),
        (SELECT id FROM attribute WHERE name = 'platinum'),
        2),
       ((SELECT id FROM metric_group WHERE name = 'rank'),
        (SELECT id FROM attribute WHERE name = 'gold'),
        3),
       ((SELECT id FROM metric_group WHERE name = 'rank'),
        (SELECT id FROM attribute WHERE name = 'silver'),
        4),
       ((SELECT id FROM metric_group WHERE name = 'rank'),
        (SELECT id FROM attribute WHERE name = 'bronze'),
        5);
