DROP TABLE IF EXISTS stat CASCADE;
CREATE TABLE stat
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    stat_min        NUMERIC,
    stat_max        NUMERIC
);

INSERT INTO stat (name,
                    stat_min,
                    stat_max)
VALUES ('health',
        0,
        200);
