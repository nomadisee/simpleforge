INSERT INTO tenant (schema_name)
VALUES ('simpleforge')
ON CONFLICT (schema_name) DO NOTHING;

CREATE SCHEMA IF NOT EXISTS simpleforge;