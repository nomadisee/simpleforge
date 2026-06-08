DROP TABLE IF EXISTS leaderboard;
CREATE TABLE leaderboard
(
    id                 UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name               TEXT        NOT NULL UNIQUE,
    columns            JSONB       NOT NULL,
    formula            JSONB       NOT NULL,
    ranking_attributes JSONB       NOT NULL,
    start_date         TIMESTAMPTZ NOT NULL,
    end_date           TIMESTAMPTZ,
    highest_wins       BOOL        NOT NULL DEFAULT TRUE,
    deleted            BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at         TIMESTAMPTZ NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_edited        TIMESTAMPTZ NOT NULL DEFAULT NOW(),


    CONSTRAINT chk_leaderboard_date_range
        CHECK (start_date <= end_date),

    CONSTRAINT chk_leaderboard_columns_json_array
        CHECK (jsonb_typeof(columns) = 'array'),

    CONSTRAINT chk_leaderboard_ranking_attributes_json_array
        CHECK (jsonb_typeof(ranking_attributes) = 'array'),

    CONSTRAINT chk_leaderboard_formula_json_object
        CHECK (jsonb_typeof(formula) = 'object')
);