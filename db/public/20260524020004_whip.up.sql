INSERT INTO client (name)
VALUES ('whip');

INSERT INTO tenant (client_id, schema_name)
VALUES (
           (SELECT c.id FROM client c WHERE c.name = 'whip' LIMIT 1),
           'whip'
       );

CREATE SCHEMA IF NOT EXISTS whip;
