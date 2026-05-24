DROP TABLE IF EXISTS attribute CASCADE;
CREATE TABLE attribute
(
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO attribute (name)
VALUES ('diamond'),
       ('platinum'),
       ('gold'),
       ('silver'),
       ('bronze');
