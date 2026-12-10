DROP TABLE IF EXISTS object_visibility_events;
DROP TABLE IF EXISTS object_access_audit;

DROP INDEX IF EXISTS idx_objects_owner_user_id;
DROP INDEX IF EXISTS idx_objects_object_key;
DROP INDEX IF EXISTS idx_object_placements_primary_node;
DROP INDEX IF EXISTS idx_object_placements_replica_node;

ALTER TABLE objects
    DROP COLUMN IF EXISTS visibility,
    DROP COLUMN IF EXISTS hidden_by,
    DROP COLUMN IF EXISTS hidden_at,
    DROP COLUMN IF EXISTS deleted_by,
    DROP COLUMN IF EXISTS deleted_at;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_objects_permission'
    ) THEN
        ALTER TABLE objects
            ADD CONSTRAINT chk_objects_permission CHECK (permission IN ('private-read', 'public-read'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_objects_owner_updated
    ON objects(owner_user_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_objects_owner_permission_updated
    ON objects(owner_user_id, permission, updated_at DESC);
