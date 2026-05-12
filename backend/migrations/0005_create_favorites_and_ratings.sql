CREATE TABLE IF NOT EXISTS favorite_assistants (
    user_id TEXT NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE,
    assistant_id TEXT NOT NULL REFERENCES assistants(id) ON UPDATE CASCADE ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, assistant_id)
);

CREATE INDEX IF NOT EXISTS idx_favorites_user_created ON favorite_assistants(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS run_ratings (
    run_id TEXT PRIMARY KEY REFERENCES assistant_runs(id) ON UPDATE CASCADE ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE,
    rating TEXT NOT NULL CHECK (rating IN ('like', 'dislike')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_run_ratings_user ON run_ratings(user_id);
