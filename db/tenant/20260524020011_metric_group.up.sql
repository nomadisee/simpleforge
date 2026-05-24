DROP TABLE IF EXISTS metric_group CASCADE;
CREATE TABLE metric_group
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE
);

INSERT INTO metric_group (name)
VALUES ('rank');
