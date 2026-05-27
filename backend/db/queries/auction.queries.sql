-- ================================================================
-- AUCTION CREATION (three-step transaction)
-- ================================================================

-- name: CreateItem :one
INSERT INTO items (seller_id, title, description, category_id, condition, metadata)
VALUES (@seller_id, @title, @description, @category_id, @condition, @metadata)
RETURNING *;

-- name: CreateItemImages :many
INSERT INTO item_images (item_id, url, sort_order)
SELECT @item_id::uuid,
       unnest(@urls::text[]),
       generate_series(0, array_length(@urls::text[], 1) - 1)
RETURNING *;

-- name: CreateAuctionAsDraft :one
INSERT INTO auctions (
    item_id,
    seller_id,
    auction_type,
    currency,
    starting_price,
    reserve_price,
    bid_increment,
    start_time,
    end_time,
    original_end_time,
    snipe_extension_sec,
    tags
)
VALUES (
    @item_id,
    @seller_id,
    @auction_type,
    @currency,
    @starting_price,
    @reserve_price,       -- NULL = no reserve
    @bid_increment,
    @start_time,
    @end_time,
    @end_time,            -- original_end_time = end_time on creation
    @snipe_extension_sec, -- NULL = use DB default (300s)
    @tags
)
RETURNING *;


-- name: CreateAuctionOutBoxEvent :one
INSERT INTO  auction_outbox (
    aggregate_id,
    event_type,
    payload
) VALUES
(
 @aggregate_id::uuid, @event_type, @payload
) RETURNING  * ;

-- name: UpdateItemFields :one
UPDATE items SET
                 title       = COALESCE(sqlc.narg('title'),
                                        title),
                 description = COALESCE(sqlc.narg('description'),
                                        description),
                 category_id = COALESCE(sqlc.narg('category_id'),
                                        category_id),
                 condition   = COALESCE(sqlc.narg('condition'),
                                        condition),
                 updated_at  = now()
WHERE id = (SELECT item_id FROM auctions WHERE auctions.id = @auction_id AND status = 'draft')
RETURNING *;


-- name: UpdateAuctionDraft :one
UPDATE auctions SET
                    currency            = COALESCE(sqlc.narg('currency'),
                                                   currency),
                    starting_price      =
                        COALESCE(sqlc.narg('starting_price'),      starting_price),
                    reserve_price       =
                        COALESCE(sqlc.narg('reserve_price'),       reserve_price),
                    bid_increment       =
                        COALESCE(sqlc.narg('bid_increment'),       bid_increment),
                    start_time          = COALESCE(sqlc.narg('start_time'),
                                                   start_time),
                    end_time            = COALESCE(sqlc.narg('end_time'),
                                                   end_time),
                    original_end_time   = COALESCE(sqlc.narg('end_time'),
                                                   original_end_time),
                    snipe_extension_sec =
                        COALESCE(sqlc.narg('snipe_extension_sec'),
                                 snipe_extension_sec),
                    tags                = COALESCE(sqlc.narg('tags'),
                                                   tags),
                    updated_at          = now()
WHERE id = @id AND seller_id = @seller_id AND status = 'draft'
RETURNING *;

-- name: GetAuction :one
SELECT  * FROM   auctions WHERE  id = @id ;

-- name: UpdateAuctionStatus :one
UPDATE auctions SET
    status = @status, updated_at = now()
WHERE id = @id RETURNING  auctions.id, auctions.status;


-- name: GetStartReadyAuction :many
SELECT  * FROM auctions WHERE  status = 'scheduled' AND  start_time >= now()  LIMIT 50 FOR  UPDATE SKIP LOCKED ;


-- name: GetExpiredAuction :many
SELECT  * FROM
              auctions
WHERE
    status = 'active' AND end_time <= now() LIMIT  50 FOR UPDATE  SKIP LOCKED ;

-- name: RemoveStaleAuctionBox :exec
DELETE FROM auction_outbox WHERE published_at IS  NOT NULL AND published_at < now() - interval  '7 days';