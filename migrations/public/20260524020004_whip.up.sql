INSERT INTO tenant (schema_name)
VALUES ('whip')
ON CONFLICT (schema_name) DO NOTHING;

CREATE SCHEMA IF NOT EXISTS whip;
