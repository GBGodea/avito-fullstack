CREATE TABLE IF NOT EXISTS assistant_runs (
    id TEXT PRIMARY KEY,
    assistant_id TEXT NOT NULL REFERENCES assistants(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    user_id TEXT NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    user_prompt TEXT NOT NULL,
    output TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'success', 'failed')),
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_runs_user_created ON assistant_runs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_runs_assistant_created ON assistant_runs(assistant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_runs_status_created ON assistant_runs(status, created_at DESC);
