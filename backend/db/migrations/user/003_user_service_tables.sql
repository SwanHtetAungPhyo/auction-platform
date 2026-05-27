-- Add bio to seller_profiles
ALTER TABLE seller_profiles ADD COLUMN bio TEXT;

-- Per-user preferences (currency, timezone, notification toggles)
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

-- Buyer/seller reviews left after an auction closes
CREATE TABLE reviews (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    reviewer_id  UUID NOT NULL REFERENCES users(id),
    reviewee_id  UUID NOT NULL REFERENCES users(id),
    auction_id   UUID NOT NULL,
    rating       SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment      TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (reviewer_id, auction_id)   -- one review per reviewer per auction
);

CREATE INDEX idx_reviews_reviewee ON reviews (reviewee_id);
