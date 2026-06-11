INSERT INTO client (name)
VALUES ('whip')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant (client_id, schema_name)
VALUES (
           (SELECT c.id FROM client c WHERE c.name = 'whip' LIMIT 1),
           'whip'
       )
ON CONFLICT (schema_name) DO NOTHING;

CREATE SCHEMA IF NOT EXISTS whip;
