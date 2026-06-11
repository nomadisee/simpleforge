INSERT INTO client (name)
VALUES ('simpleforge')
ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant (client_id, schema_name)
VALUES (
           (SELECT c.id FROM client c WHERE c.name = 'simpleforge' LIMIT 1),
           'simpleforge'
       )
ON CONFLICT (schema_name) DO NOTHING;

CREATE SCHEMA IF NOT EXISTS simpleforge;