CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Bids
CREATE TABLE bids (
                      id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                      auction_id          UUID NOT NULL,      -- NOT a FK — auction lives in auction_db
                      bidder_id           UUID NOT NULL,      -- NOT a FK — user lives in user_db
                      amount              BIGINT NOT NULL CHECK (amount > 0),
                      currency            CHAR(3) NOT NULL DEFAULT 'USD',
                      max_amount          BIGINT,             -- proxy/auto-bid ceiling
                      status              VARCHAR(20) NOT NULL DEFAULT 'accepted'
                          CHECK (status IN ('accepted', 'outbid', 'rejected', 'won', 'lost')),
                      rejection_reason    VARCHAR(50),
                      idempotency_key     VARCHAR(64) NOT NULL,
                      placed_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
                      updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Critical: unique constraint prevents duplicate bids from retries
CREATE UNIQUE INDEX idx_bids_idempotency ON bids (auction_id, idempotency_key);
CREATE INDEX idx_bids_auction ON bids (auction_id, amount DESC);
CREATE INDEX idx_bids_bidder ON bids (bidder_id, placed_at DESC);
CREATE INDEX idx_bids_status ON bids (auction_id, status) WHERE status = 'accepted';

-- Bid history (for auto-bid / proxy bid audit trail)
CREATE TABLE bid_auto_log (
                              id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                              bid_id          UUID NOT NULL REFERENCES bids(id),
                              auction_id      UUID NOT NULL,
                              previous_amount BIGINT NOT NULL,
                              new_amount      BIGINT NOT NULL,
                              triggered_by    UUID NOT NULL,          -- the competing bid that triggered auto-increment
                              created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_auto_log_bid ON bid_auto_log (bid_id);

-- Watchlist (users watching auctions they haven't bid on)
CREATE TABLE watchlist (
                           user_id     UUID NOT NULL,
                           auction_id  UUID NOT NULL,
                           created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                           PRIMARY KEY (user_id, auction_id)
);

CREATE INDEX idx_watchlist_auction ON watchlist (auction_id);

-- Denormalized auction snapshot (refreshed from Kafka events)
-- Bidding service reads this instead of calling auction service on every bid
CREATE TABLE auction_snapshots (
                                   auction_id      UUID PRIMARY KEY,
                                   seller_id       UUID NOT NULL,
                                   status          VARCHAR(20) NOT NULL,
                                   auction_type    VARCHAR(20) NOT NULL,
                                   currency        CHAR(3) NOT NULL,
                                   starting_price  BIGINT NOT NULL,
                                   reserve_price   BIGINT,
                                   bid_increment   BIGINT NOT NULL,
                                   end_time        TIMESTAMPTZ NOT NULL,
                                   updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Outbox for bid events
CREATE TABLE bid_outbox (
                            id              BIGSERIAL PRIMARY KEY,
                            aggregate_id    UUID NOT NULL,
                            event_type      VARCHAR(50) NOT NULL,   -- 'bid.placed', 'bid.outbid'
                            payload         JSONB NOT NULL,
                            created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                            published_at    TIMESTAMPTZ
);

CREATE INDEX idx_bid_outbox_unpub ON bid_outbox (created_at)
    WHERE published_at IS NULL;