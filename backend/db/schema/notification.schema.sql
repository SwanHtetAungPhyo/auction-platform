CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Notification preferences per user
CREATE TABLE notification_preferences (
                                          user_id         UUID PRIMARY KEY,
                                          email_enabled   BOOLEAN NOT NULL DEFAULT true,
                                          push_enabled    BOOLEAN NOT NULL DEFAULT true,
                                          sms_enabled     BOOLEAN NOT NULL DEFAULT false,
                                          outbid_alert    BOOLEAN NOT NULL DEFAULT true,
                                          auction_ending  BOOLEAN NOT NULL DEFAULT true,
                                          auction_won     BOOLEAN NOT NULL DEFAULT true,
                                          payment_update  BOOLEAN NOT NULL DEFAULT true,
                                          updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Notification log (delivery tracking)
CREATE TABLE notifications (
                               id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                               user_id         UUID NOT NULL,
                               channel         VARCHAR(10) NOT NULL CHECK (channel IN ('email', 'push', 'sms')),
                               type            VARCHAR(50) NOT NULL,   -- 'outbid', 'auction_won', 'payment_received'
                               subject         VARCHAR(200),
                               body            TEXT,
                               reference_id    UUID,                   -- auction_id or bid_id
                               reference_type  VARCHAR(30),            -- 'auction', 'bid', 'transaction'
                               status          VARCHAR(20) NOT NULL DEFAULT 'pending'
                                   CHECK (status IN ('pending', 'sent', 'delivered', 'failed', 'bounced')),
                               failure_reason  TEXT,
                               sent_at         TIMESTAMPTZ,
                               delivered_at    TIMESTAMPTZ,
                               created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user ON notifications (user_id, created_at DESC);
CREATE INDEX idx_notifications_status ON notifications (status) WHERE status = 'pending';
CREATE INDEX idx_notifications_ref ON notifications (reference_id, reference_type);
