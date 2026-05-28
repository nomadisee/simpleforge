DROP TABLE IF EXISTS attribute CASCADE;
CREATE TABLE attribute
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL
);

INSERT INTO attribute (name)
VALUES ('diamond'),
       ('platinum'),
       ('gold'),
       ('silver'),
       ('bronze');
