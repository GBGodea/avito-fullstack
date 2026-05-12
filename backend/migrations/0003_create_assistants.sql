CREATE TABLE IF NOT EXISTS assistants (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    category_id TEXT NOT NULL REFERENCES categories(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    model TEXT NOT NULL,
    system_prompt TEXT NOT NULL,
    user_prompt_example TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    tags TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_assistants_category_active ON assistants(category_id, active);
CREATE INDEX IF NOT EXISTS idx_assistants_active_created ON assistants(active, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_assistants_name_lower ON assistants((lower(name)));
CREATE INDEX IF NOT EXISTS idx_assistants_description_lower ON assistants((lower(description)));
CREATE INDEX IF NOT EXISTS idx_assistants_tags_gin ON assistants USING GIN(tags);
