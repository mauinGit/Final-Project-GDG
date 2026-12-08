-- Login memakai username (FR-01). Email tidak lagi wajib.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS username   VARCHAR(50),
    ADD COLUMN IF NOT EXISTS name       VARCHAR(100),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- Akun lama: username diambil dari bagian depan email.
UPDATE users SET username = LOWER(split_part(email, '@', 1)) WHERE username IS NULL;

-- Jika ada username kembar, tambahkan id di belakangnya.
UPDATE users u SET username = u.username || u.id
WHERE EXISTS (
    SELECT 1 FROM users o WHERE LOWER(o.username) = LOWER(u.username) AND o.id < u.id
);

UPDATE users SET name = INITCAP(username) WHERE name IS NULL;

ALTER TABLE users
    ALTER COLUMN username SET NOT NULL,
    ALTER COLUMN name SET NOT NULL,
    ALTER COLUMN email DROP NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower ON users (LOWER(username));

-- Sesi "tetap masuk" (FR-05): sifat sesi diwariskan saat token diperbarui.
ALTER TABLE refresh_tokens
    ADD COLUMN IF NOT EXISTS remember BOOLEAN NOT NULL DEFAULT false;
