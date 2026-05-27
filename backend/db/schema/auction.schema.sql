CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";   -- fuzzy text search

-- Categories (hierarchical via ltree or materialized path)
CREATE TABLE categories (
                            id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                            name        VARCHAR(100) NOT NULL,
                            slug        VARCHAR(100) NOT NULL UNIQUE,
                            parent_id   UUID REFERENCES categories(id),
                            path        TEXT NOT NULL,              -- e.g. "electronics.phones.iphone"
                            depth       SMALLINT NOT NULL DEFAULT 0,
                            sort_order  INT NOT NULL DEFAULT 0,
                            active      BOOLEAN NOT NULL DEFAULT true,
                            created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                            updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_categories_path ON categories USING btree (path);
CREATE INDEX idx_categories_parent ON categories (parent_id);

-- Items (the physical thing being sold)
CREATE TABLE items (
                       id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                       seller_id   UUID NOT NULL,              -- references user_db.users(id) — NOT a FK
                       title       VARCHAR(200) NOT NULL,
                       description TEXT,
                       category_id UUID NOT NULL REFERENCES categories(id),
                       condition   VARCHAR(20) NOT NULL CHECK (condition IN ('new', 'like_new', 'good', 'fair', 'poor')),
                       metadata    JSONB DEFAULT '{}',         -- flexible attributes per category
                       created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                       updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_items_seller ON items (seller_id);
CREATE INDEX idx_items_category ON items (category_id);

-- Item images
CREATE TABLE item_images (
                             id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                             item_id     UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
                             url         TEXT NOT NULL,
                             sort_order  SMALLINT NOT NULL DEFAULT 0,
                             alt_text    VARCHAR(200),
                             created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_item_images_item ON item_images (item_id);

-- Auctions (the sale event for an item)
CREATE TABLE auctions (
                          id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                          item_id             UUID NOT NULL REFERENCES items(id),
                          seller_id           UUID NOT NULL,

    -- Type & status
                          auction_type        VARCHAR(20) NOT NULL CHECK (auction_type IN ('english', 'dutch', 'sealed', 'vickrey')),
                          status              VARCHAR(20) NOT NULL DEFAULT 'draft'
                              CHECK (status IN ('draft', 'scheduled', 'active', 'closing', 'closed', 'cancelled')),

    -- Pricing (stored as minor units, e.g. cents)
                          currency            CHAR(3) NOT NULL DEFAULT 'USD',
                          starting_price      BIGINT NOT NULL CHECK (starting_price > 0),
                          reserve_price       BIGINT,             -- NULL = no reserve
                          bid_increment       BIGINT NOT NULL CHECK (bid_increment > 0),
                          current_price       BIGINT,             -- denormalized from bidding service events
                          bid_count           INT NOT NULL DEFAULT 0,

    -- Timing
                          start_time          TIMESTAMPTZ NOT NULL,
                          end_time            TIMESTAMPTZ NOT NULL,
                          original_end_time   TIMESTAMPTZ NOT NULL, -- before any snipe extensions
                          snipe_extension_sec INT DEFAULT 300,      -- extend by 5 min if bid in last 5 min

    -- Outcome
                          winner_id           UUID,
                          final_price         BIGINT,
                          reserve_met         BOOLEAN,

    -- Search
                          tags                TEXT[] DEFAULT '{}',

    -- Audit
                          cancelled_reason    TEXT,
                          created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
                          updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

                          CONSTRAINT chk_end_after_start CHECK (end_time > start_time)
);

CREATE INDEX idx_auctions_status ON auctions (status);
CREATE INDEX idx_auctions_seller ON auctions (seller_id);
CREATE INDEX idx_auctions_end_time ON auctions (end_time) WHERE status IN ('active', 'closing');
CREATE INDEX idx_auctions_category ON auctions (item_id);  -- join through items
CREATE INDEX idx_auctions_tags ON auctions USING gin (tags);
CREATE INDEX idx_auctions_created ON auctions (created_at DESC);

-- Outbox table for reliable event publishing (transactional outbox pattern)
-- A background worker polls this and publishes to Kafka, then marks as sent.
CREATE TABLE auction_outbox (
                                id              BIGSERIAL PRIMARY KEY,
                                aggregate_id    UUID NOT NULL,          -- auction ID
                                event_type      VARCHAR(50) NOT NULL,   -- e.g. 'auction.published', 'auction.closed'
                                payload         JSONB NOT NULL,
                                created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                                published_at    TIMESTAMPTZ           -- NULL = not yet sent to Kafka
);


CREATE INDEX idx_outbox_unpublished ON auction_outbox (created_at)
    WHERE published_at IS NULL;