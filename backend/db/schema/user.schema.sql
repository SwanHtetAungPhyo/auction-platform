-- Users
CREATE TABLE users (
                       id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                       email           CITEXT NOT NULL UNIQUE,
                       display_name    VARCHAR(100) NOT NULL,
                       google_id       TEXT UNIQUE,
                       password_hash   TEXT,
                       avatar_url      TEXT,
                       phone           VARCHAR(20),
                       active          BOOLEAN NOT NULL DEFAULT true,
                       email_verified  BOOLEAN NOT NULL DEFAULT false,
                       created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                       updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users (email);

-- User roles (many-to-many)
CREATE TABLE user_roles (
                            user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                            role        VARCHAR(20) NOT NULL CHECK (role IN ('buyer', 'seller', 'admin')),
                            granted_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                            PRIMARY KEY (user_id, role)
);

-- Addresses (user can have multiple)
CREATE TABLE addresses (
                           id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                           user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                           label       VARCHAR(50),                -- e.g. "Home", "Office"
                           line1       VARCHAR(200) NOT NULL,
                           line2       VARCHAR(200),
                           city        VARCHAR(100) NOT NULL,
                           state       VARCHAR(100),
                           postal_code VARCHAR(20) NOT NULL,
                           country     CHAR(2) NOT NULL,           -- ISO 3166-1 alpha-2
                           is_default  BOOLEAN NOT NULL DEFAULT false,
                           created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_addresses_user ON addresses (user_id);

-- Seller verification
CREATE TABLE seller_profiles (
                                 user_id             UUID PRIMARY KEY REFERENCES users(id),
                                 business_name       VARCHAR(200),
                                 bio                 TEXT,
                                 government_id_hash  TEXT,               -- hashed, never stored plaintext
                                 verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
                                     CHECK (verification_status IN ('pending', 'verified', 'rejected')),
                                 rating              NUMERIC(3,2) DEFAULT 0.00,
                                 total_sales         BIGINT DEFAULT 0,
                                 total_auctions      INT DEFAULT 0,
                                 verified_at         TIMESTAMPTZ,
                                 created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
                                 updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Per-user preferences
CREATE TABLE user_preferences (
                                   user_id               UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
                                   outbid_alerts         BOOLEAN NOT NULL DEFAULT true,
                                   auction_ending_alerts BOOLEAN NOT NULL DEFAULT true,
                                   payment_alerts        BOOLEAN NOT NULL DEFAULT true,
                                   preferred_channel     VARCHAR(10) NOT NULL DEFAULT 'email'
                                       CHECK (preferred_channel IN ('email', 'sms', 'push')),
                                   currency              CHAR(3)  NOT NULL DEFAULT 'USD',
                                   timezone              TEXT     NOT NULL DEFAULT 'UTC',
                                   updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Buyer/seller reviews
CREATE TABLE reviews (
                         id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                         reviewer_id  UUID NOT NULL REFERENCES users(id),
                         reviewee_id  UUID NOT NULL REFERENCES users(id),
                         auction_id   UUID NOT NULL,
                         rating       SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
                         comment      TEXT,
                         created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
                         UNIQUE (reviewer_id, auction_id)
);

CREATE INDEX idx_reviews_reviewee ON reviews (reviewee_id);

-- Refresh tokens / sessions
CREATE TABLE refresh_tokens (
                                id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                                user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                token_hash  TEXT NOT NULL UNIQUE,
                                expires_at  TIMESTAMPTZ NOT NULL,
                                revoked_at  TIMESTAMPTZ,
                                created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                                user_agent  TEXT,
                                ip_address  TEXT,
                                last_seen   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id);
CREATE INDEX idx_refresh_tokens_expires ON refresh_tokens (expires_at)
    WHERE revoked_at IS NULL;
CREATE INDEX idx_refresh_tokens_user_active ON refresh_tokens (user_id, last_seen DESC)
    WHERE revoked_at IS NULL;