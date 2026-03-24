ALTER TABLE users
    ADD COLUMN IF NOT EXISTS phone VARCHAR(30) NULL,
    ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255) NULL;

ALTER TABLE users
    ALTER COLUMN email DROP NOT NULL,
    ALTER COLUMN username DROP NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'chk_users_contact_required'
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT chk_users_contact_required
            CHECK (
                COALESCE(NULLIF(BTRIM(email), ''), NULLIF(BTRIM(phone), '')) IS NOT NULL
            );
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_unique
    ON users (phone)
    WHERE phone IS NOT NULL;
