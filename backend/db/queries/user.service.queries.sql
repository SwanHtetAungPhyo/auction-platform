-- ═══════════════════════════════════════════════════════════════════════════
-- Profile management
-- ═══════════════════════════════════════════════════════════════════════════

-- name: GetUserById :one
SELECT * FROM users WHERE id = @user_id;

-- name: UpdateUser :one
UPDATE users
SET display_name = COALESCE(NULLIF(@display_name, ''), display_name),
    avatar_url   = COALESCE(NULLIF(@avatar_url, ''), avatar_url),
    updated_at   = now()
WHERE id = @user_id
RETURNING *;

-- Soft-delete: preserves FK references from bids, reviews, etc.
-- name: DeleteUser :exec
UPDATE users SET active = false, updated_at = now() WHERE id = @user_id;

-- name: BatchGetUsers :many
SELECT * FROM users WHERE id = ANY(@user_ids::uuid[]);

-- name: SearchUsers :many
SELECT * FROM users
WHERE active = true
  AND (display_name ILIKE '%' || @query || '%'
    OR email::text ILIKE '%' || @query || '%')
ORDER BY display_name
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: SearchUsersCount :one
SELECT COUNT(*) FROM users
WHERE active = true
  AND (display_name ILIKE '%' || @query || '%'
    OR email::text ILIKE '%' || @query || '%');

-- name: CheckEmailExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE email = @email) AS exists;

-- ═══════════════════════════════════════════════════════════════════════════
-- Seller verification
-- ═══════════════════════════════════════════════════════════════════════════

-- name: GetSellerProfile :one
SELECT * FROM seller_profiles WHERE user_id = @user_id;

-- Re-submission resets status to pending.
-- name: UpsertSellerProfile :one
INSERT INTO seller_profiles (user_id, business_name, bio, government_id_hash)
VALUES (@user_id, @business_name, @bio, @government_id_hash)
ON CONFLICT (user_id) DO UPDATE
    SET business_name       = EXCLUDED.business_name,
        bio                 = EXCLUDED.bio,
        government_id_hash  = EXCLUDED.government_id_hash,
        verification_status = 'pending',
        updated_at          = now()
RETURNING *;

-- name: ApproveSellerVerification :one
UPDATE seller_profiles
SET verification_status = 'verified',
    verified_at         = now(),
    updated_at          = now()
WHERE user_id = @user_id
RETURNING *;

-- name: RejectSellerVerification :one
UPDATE seller_profiles
SET verification_status = 'rejected',
    updated_at          = now()
WHERE user_id = @user_id
RETURNING *;

-- Granted in the same transaction as ApproveSellerVerification.
-- name: GrantSellerRole :exec
INSERT INTO user_roles (user_id, role)
VALUES (@user_id, 'seller')
ON CONFLICT DO NOTHING;

-- ═══════════════════════════════════════════════════════════════════════════
-- Address management
-- ═══════════════════════════════════════════════════════════════════════════

-- name: AddAddress :one
INSERT INTO addresses (user_id, label, line1, line2, city, state, postal_code, country, is_default)
VALUES (@user_id, @label, @line1, @line2, @city, @state, @postal_code, @country, @is_default)
RETURNING *;

-- name: UpdateAddress :one
UPDATE addresses
SET line1       = COALESCE(NULLIF(@line1, ''), line1),
    line2       = @line2,
    city        = COALESCE(NULLIF(@city, ''), city),
    state       = @state,
    postal_code = COALESCE(NULLIF(@postal_code, ''), postal_code),
    country     = COALESCE(NULLIF(@country, ''), country)
WHERE id = @address_id AND user_id = @user_id
RETURNING *;

-- name: DeleteAddress :exec
DELETE FROM addresses WHERE id = @address_id AND user_id = @user_id;

-- name: ListAddresses :many
SELECT * FROM addresses
WHERE user_id = @user_id
ORDER BY is_default DESC, created_at;

-- SetDefaultAddress runs as two queries in a transaction:
-- 1) UnsetDefaultAddresses  2) SetDefaultAddress
-- name: UnsetDefaultAddresses :exec
UPDATE addresses SET is_default = false WHERE user_id = @user_id;

-- name: SetDefaultAddress :one
UPDATE addresses
SET is_default = true
WHERE id = @address_id AND user_id = @user_id
RETURNING *;

-- ═══════════════════════════════════════════════════════════════════════════
-- User preferences
-- ═══════════════════════════════════════════════════════════════════════════

-- name: GetUserPreferences :one
SELECT * FROM user_preferences WHERE user_id = @user_id;

-- name: UpsertUserPreferences :one
INSERT INTO user_preferences
    (user_id, outbid_alerts, auction_ending_alerts, payment_alerts,
     preferred_channel, currency, timezone)
VALUES
    (@user_id, @outbid_alerts, @auction_ending_alerts, @payment_alerts,
     @preferred_channel, @currency, @timezone)
ON CONFLICT (user_id) DO UPDATE
    SET outbid_alerts         = EXCLUDED.outbid_alerts,
        auction_ending_alerts = EXCLUDED.auction_ending_alerts,
        payment_alerts        = EXCLUDED.payment_alerts,
        preferred_channel     = EXCLUDED.preferred_channel,
        currency              = EXCLUDED.currency,
        timezone              = EXCLUDED.timezone,
        updated_at            = now()
RETURNING *;

-- ═══════════════════════════════════════════════════════════════════════════
-- Reviews & rating
-- ═══════════════════════════════════════════════════════════════════════════

-- UNIQUE(reviewer_id, auction_id) prevents double-reviewing the same auction.
-- name: CreateReview :one
INSERT INTO reviews (reviewer_id, reviewee_id, auction_id, rating, comment)
VALUES (@reviewer_id, @reviewee_id, @auction_id, @rating, @comment)
RETURNING *;

-- name: GetReviewsByUser :many
SELECT * FROM reviews
WHERE reviewee_id = @user_id
ORDER BY created_at DESC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: GetReviewsByUserCount :one
SELECT COUNT(*) FROM reviews WHERE reviewee_id = @user_id;

-- name: GetUserRating :one
SELECT COALESCE(AVG(rating), 0)::double precision AS rating,
       COUNT(*)::int                               AS total_reviews
FROM reviews
WHERE reviewee_id = @user_id;

-- Call after CreateReview to keep the denormalized column in sync.
-- name: RefreshSellerRating :exec
UPDATE seller_profiles
SET rating     = (SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE reviewee_id = @user_id),
    updated_at = now()
WHERE user_id = @user_id;

-- ═══════════════════════════════════════════════════════════════════════════
-- Admin
-- ═══════════════════════════════════════════════════════════════════════════

-- name: SuspendUser :one
UPDATE users
SET active = false, updated_at = now()
WHERE id = @user_id
RETURNING *;

-- name: ReactivateUser :one
UPDATE users
SET active = true, updated_at = now()
WHERE id = @user_id
RETURNING *;

-- Flagged = suspended (active=false). Ordered newest first.
-- name: ListFlaggedUsers :many
SELECT * FROM users
WHERE active = false
ORDER BY updated_at DESC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: ListFlaggedUsersCount :one
SELECT COUNT(*) FROM users WHERE active = false;
