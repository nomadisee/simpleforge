DROP TABLE IF EXISTS player CASCADE;
CREATE TABLE player
(
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE
);

INSERT INTO player (name)
VALUES ('E'),
       ('Z'),
       ('Kul'),
       ('Kaede'),
       ('Sio'),
       ('Kai');
