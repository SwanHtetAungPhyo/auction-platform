ALTER TABLE refresh_tokens
    ADD COLUMN user_agent TEXT,
    ADD COLUMN ip_address TEXT,
    ADD COLUMN last_seen  TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE INDEX idx_refresh_tokens_user_active ON refresh_tokens (user_id, last_seen DESC)
    WHERE revoked_at IS NULL;
