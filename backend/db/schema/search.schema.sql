CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Tracks which auctions have been indexed and their versions
CREATE TABLE index_state (
                             auction_id      UUID PRIMARY KEY,
                             last_event_id   BIGINT NOT NULL,        -- Kafka offset or outbox ID
                             indexed_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Search analytics (what people search for)
CREATE TABLE search_logs (
                             id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                             user_id         UUID,
                             query           TEXT NOT NULL,
                             filters         JSONB DEFAULT '{}',
                             result_count    INT NOT NULL,
                             clicked_id      UUID,                   -- which auction they clicked
                             created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_search_logs_created ON search_logs (created_at DESC);
CREATE INDEX idx_search_logs_query ON search_logs USING gin (query gin_trgm_ops);


-- ================================================================
-- REVIEWS (could be its own service or live in user_db)
-- Shown here as a separate schema in user_db
-- ================================================================

CREATE TABLE reviews (
                         id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                         auction_id      UUID NOT NULL,
                         reviewer_id     UUID NOT NULL REFERENCES users(id),
                         reviewee_id     UUID NOT NULL REFERENCES users(id),
                         role            VARCHAR(10) NOT NULL CHECK (role IN ('buyer', 'seller')),
                         rating          SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
                         comment         TEXT,
                         created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- One review per role per auction
                         CONSTRAINT uq_review_per_auction UNIQUE (auction_id, reviewer_id, role)
);

CREATE INDEX idx_reviews_reviewee ON reviews (reviewee_id, created_at DESC);
CREATE INDEX idx_reviews_auction ON reviews (auction_id);
