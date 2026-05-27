CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Transactions (the core ledger)
CREATE TABLE transactions (
                              id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                              auction_id          UUID NOT NULL,
                              user_id             UUID NOT NULL,
                              type                VARCHAR(30) NOT NULL
                                  CHECK (type IN ('escrow_hold', 'escrow_capture', 'escrow_release', 'payout', 'refund', 'platform_fee')),
                              status              VARCHAR(20) NOT NULL DEFAULT 'pending'
                                  CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled')),
                              amount              BIGINT NOT NULL,
                              currency            CHAR(3) NOT NULL DEFAULT 'USD',
                              platform_fee        BIGINT DEFAULT 0,
                              payment_method_id   UUID,
                              external_ref        VARCHAR(200),       -- Stripe/PayPal transaction ID
                              parent_tx_id        UUID REFERENCES transactions(id),  -- links capture to its escrow hold
                              failure_reason      TEXT,
                              idempotency_key     VARCHAR(64) NOT NULL,
                              created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
                              completed_at        TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_tx_idempotency ON transactions (idempotency_key);
CREATE INDEX idx_tx_auction ON transactions (auction_id);
CREATE INDEX idx_tx_user ON transactions (user_id, created_at DESC);
CREATE INDEX idx_tx_status ON transactions (status) WHERE status IN ('pending', 'processing');
CREATE INDEX idx_tx_parent ON transactions (parent_tx_id);

-- Double-entry ledger (for accounting reconciliation)
CREATE TABLE ledger_entries (
                                id              BIGSERIAL PRIMARY KEY,
                                transaction_id  UUID NOT NULL REFERENCES transactions(id),
                                account_type    VARCHAR(30) NOT NULL
                                    CHECK (account_type IN ('buyer_escrow', 'seller_receivable', 'platform_revenue', 'payment_provider')),
                                account_id      UUID NOT NULL,          -- user_id or platform account ID
                                debit           BIGINT NOT NULL DEFAULT 0,
                                credit          BIGINT NOT NULL DEFAULT 0,
                                currency        CHAR(3) NOT NULL DEFAULT 'USD',
                                description     TEXT,
                                created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

                                CONSTRAINT chk_debit_or_credit CHECK (
                                    (debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0)
                                    )
);

CREATE INDEX idx_ledger_tx ON ledger_entries (transaction_id);
CREATE INDEX idx_ledger_account ON ledger_entries (account_type, account_id);

-- Payment methods (tokenized references — actual card data is at Stripe)
CREATE TABLE payment_methods (
                                 id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                                 user_id         UUID NOT NULL,
                                 provider        VARCHAR(20) NOT NULL CHECK (provider IN ('stripe', 'paypal', 'bank_transfer')),
                                 provider_ref    VARCHAR(200) NOT NULL,  -- Stripe payment method ID
                                 type            VARCHAR(20) NOT NULL,   -- 'card', 'bank_account'
                                 last_four       CHAR(4),
                                 brand           VARCHAR(20),            -- 'visa', 'mastercard'
                                 exp_month       SMALLINT,
                                 exp_year        SMALLINT,
                                 is_default      BOOLEAN NOT NULL DEFAULT false,
                                 active          BOOLEAN NOT NULL DEFAULT true,
                                 created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_payment_methods_user ON payment_methods (user_id);

-- Outbox
CREATE TABLE payment_outbox (
                                id              BIGSERIAL PRIMARY KEY,
                                aggregate_id    UUID NOT NULL,
                                event_type      VARCHAR(50) NOT NULL,
                                payload         JSONB NOT NULL,
                                created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                                published_at    TIMESTAMPTZ
);

CREATE INDEX idx_payment_outbox_unpub ON payment_outbox (created_at)
    WHERE published_at IS NULL;
