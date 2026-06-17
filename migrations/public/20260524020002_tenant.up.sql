CREATE TABLE IF NOT EXISTS tenant
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schema_name TEXT NOT NULL UNIQUE
);