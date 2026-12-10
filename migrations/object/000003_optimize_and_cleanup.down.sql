DROP INDEX IF EXISTS idx_objects_owner_permission_updated;
DROP INDEX IF EXISTS idx_objects_owner_updated;

ALTER TABLE objects DROP CONSTRAINT IF EXISTS chk_objects_permission;

ALTER TABLE objects
    ADD COLUMN IF NOT EXISTS visibility TEXT NOT NULL DEFAULT 'visible',
    ADD COLUMN IF NOT EXISTS hidden_by UUID,
    ADD COLUMN IF NOT EXISTS hidden_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS deleted_by UUID,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_objects_owner_user_id ON objects(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_objects_object_key ON objects(object_key);
CREATE INDEX IF NOT EXISTS idx_object_placements_primary_node ON object_placements(primary_node_id);
CREATE INDEX IF NOT EXISTS idx_object_placements_replica_node ON object_placements(replica_node_id);

CREATE TABLE IF NOT EXISTS object_access_audit (
    id UUID PRIMARY KEY,
    object_id UUID REFERENCES objects(id) ON DELETE SET NULL,
    owner_user_id UUID,
    action TEXT NOT NULL,
    status TEXT NOT NULL,
    source_ip TEXT,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_object_access_audit_object_id ON object_access_audit(object_id);
CREATE INDEX IF NOT EXISTS idx_object_access_audit_owner_user_id ON object_access_audit(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_object_access_audit_created_at ON object_access_audit(created_at);

CREATE TABLE IF NOT EXISTS object_visibility_events (
    id UUID PRIMARY KEY,
    object_id UUID NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
    actor_user_id UUID NOT NULL,
    actor_role TEXT NOT NULL,
    action TEXT NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_object_visibility_events_object_id ON object_visibility_events(object_id);
CREATE INDEX IF NOT EXISTS idx_object_visibility_events_actor_user_id ON object_visibility_events(actor_user_id);
CREATE INDEX IF NOT EXISTS idx_object_visibility_events_created_at ON object_visibility_events(created_at);
