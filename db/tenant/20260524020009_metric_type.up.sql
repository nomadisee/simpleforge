DROP TABLE IF EXISTS metric_type CASCADE;
CREATE TABLE metric_type
(
    id   INT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO metric_type (id, name)
VALUES (1, 'stat'),
       (2, 'attribute');
