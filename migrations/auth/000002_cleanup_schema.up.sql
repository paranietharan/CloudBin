DROP TABLE IF EXISTS user_tokens;
DROP TABLE IF EXISTS user_otps;

ALTER TABLE users DROP COLUMN IF EXISTS deleted_at;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_users_role'
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT chk_users_role CHECK (role IN ('user', 'admin', 'owner'));
    END IF;
END $$;
