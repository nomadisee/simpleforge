DROP TABLE IF EXISTS stat CASCADE;
CREATE TABLE stat
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    min_value  NUMERIC,
    max_value  NUMERIC
);

INSERT INTO stat (name,
                  min_value,
                  max_value)
VALUES ('health',
        0,
        200);
