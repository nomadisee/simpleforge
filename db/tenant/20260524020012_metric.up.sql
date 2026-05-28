DROP TABLE IF EXISTS metric CASCADE;
CREATE TABLE metric
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    metric_type_id  INT  NOT NULL,
    metric_group_id UUID,

    stat_value      NUMERIC,
    stat_min        NUMERIC,
    stat_max        NUMERIC,
    attribute_id    UUID,

    CONSTRAINT fk_metric_type
        FOREIGN KEY (metric_type_id)
            REFERENCES metric_type (id),

    CONSTRAINT fk_metric_group
        FOREIGN KEY (metric_group_id)
            REFERENCES metric_group (id),

    CONSTRAINT fk_metric_attribute
        FOREIGN KEY (attribute_id)
            REFERENCES attribute (id),

    CONSTRAINT uq_metric_identity
        UNIQUE (name, metric_type_id, metric_group_id),

    CONSTRAINT chk_metric_value_matches_type
        CHECK (
            (
                metric_type_id = 1
                    AND attribute_id IS NULL
                    AND metric_group_id IS NULL

                    AND stat_value IS NOT NULL
                    AND stat_min IS NOT NULL
                    AND stat_max IS NOT NULL
                    AND stat_value BETWEEN stat_min AND stat_max
                )
                OR
            (
                metric_type_id = 2
                    AND stat_value IS NULL
                    AND stat_min IS NULL
                    AND stat_max IS NULL

                    AND attribute_id IS NOT NULL
                    AND metric_group_id IS NOT NULL
                )
            )
);

INSERT INTO metric (name,
                    metric_type_id,
                    metric_group_id,
                    stat_value,
                    stat_min,
                    stat_max,
                    attribute_id)
VALUES ('rank',
        (SELECT id FROM metric_type WHERE name = 'attribute'),
        (SELECT id FROM metric_group WHERE name = 'rank'),
        NULL,
        NULL,
        NULL,
        (SELECT id FROM attribute WHERE name = 'diamond')),
       ('health',
        (SELECT id FROM metric_type WHERE name = 'stat'),
        NULL,
        120,
        0,
        200,
        NULL);
