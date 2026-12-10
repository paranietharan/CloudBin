CREATE TABLE IF NOT EXISTS objects (
    id UUID PRIMARY KEY,
    owner_user_id UUID NOT NULL,
    object_key TEXT NOT NULL,
    content_type TEXT,
    size_bytes BIGINT NOT NULL,
    etag TEXT,
    storage_key TEXT,
    permission TEXT NOT NULL DEFAULT 'private-read' CHECK (permission IN ('private-read', 'public-read')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (owner_user_id, object_key)
);

CREATE INDEX IF NOT EXISTS idx_objects_owner_updated
    ON objects(owner_user_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_objects_owner_permission_updated
    ON objects(owner_user_id, permission, updated_at DESC);

CREATE TABLE IF NOT EXISTS object_placements (
    object_id UUID PRIMARY KEY REFERENCES objects(id) ON DELETE CASCADE,
    primary_node_id TEXT NOT NULL,
    replica_node_id TEXT NOT NULL,
    nodes TEXT[],
    placement_version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (primary_node_id <> replica_node_id)
);

CREATE TABLE IF NOT EXISTS storage_cleanup (
    storage_key TEXT PRIMARY KEY,
    nodes TEXT[] NOT NULL,
    eligible_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '1 hour'
);

CREATE INDEX IF NOT EXISTS idx_storage_cleanup_due
    ON storage_cleanup(eligible_at);
