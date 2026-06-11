CREATE TABLE IF NOT EXISTS tenant
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id   UUID NOT NULL
        REFERENCES client (id),
    schema_name TEXT NOT NULL UNIQUE
);