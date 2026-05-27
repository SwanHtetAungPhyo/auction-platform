package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	auctionV1 "auction-service/gen/auction/v1"
	userV1 "auction-service/gen/user/v1"
	store "auction-service/internal/repo"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (a *AuctionServer) CreateAuction(ctx context.Context, req *auctionV1.CreateAuctionRequest) (*auctionV1.CreateAuctionResponse, error) {
	logger := log.With().Str("rpc", "CreateAuction").Logger()

	sellerID := callerId(ctx)
	if sellerID == "" {
		logger.Warn().Msg("request missing x-user-id")
		return nil, status.Error(codes.Unauthenticated, "missing caller identity")
	}
	logger = logger.With().Str("seller_id", sellerID).Logger()
	logger.Info().Str("title", req.Title).Str("type", req.Type.String()).Msg("received CreateAuction request")

	// Step 1 — verify seller is approved
	profileResp, err := a.userClient.GetSellerProfile(ctx, &userV1.GetSellerProfileRequest{UserId: sellerID})
	if err != nil {
		logger.Error().Err(err).Msg("failed to reach user-service")
		return nil, status.Errorf(codes.Internal, "could not reach user-service: %v", err)
	}
	verStatus := profileResp.Profile.VerificationStatus
	if verStatus != userV1.VerificationStatus_VERIFICATION_STATUS_VERIFIED {
		logger.Warn().Str("verification_status", verStatus.String()).Msg("seller not verified, rejecting")
		return nil, status.Error(codes.PermissionDenied, "seller is not verified")
	}
	logger.Debug().Msg("seller verification passed")

	// Step 2 — marshal item_metadata (map → JSON)
	metadata, err := metadataToJSON(req.ItemMetadata)
	if err != nil {
		logger.Error().Err(err).Msg("failed to marshal item_metadata")
		return nil, status.Error(codes.InvalidArgument, "invalid item_metadata")
	}

	// Step 3 — resolve snipe extension (proto Duration → nullable int32 seconds)
	var snipeSec sql.NullInt32
	if req.SnipeExtension != nil {
		snipeSec = sql.NullInt32{Int32: int32(req.SnipeExtension.AsDuration().Seconds()), Valid: true}
	}

	// Step 4 — resolve reserve price (nullable Money)
	var reservePrice sql.NullInt64
	if req.ReservePrice != nil {
		reservePrice = sql.NullInt64{Int64: req.ReservePrice.AmountMinor, Valid: true}
	}

	// Step 5 — three inserts + outbox in one transaction
	var (
		newItem     store.Item
		newImages   []store.ItemImage
		newAuction  store.Auction
		outboxEvent store.AuctionOutbox
	)

	err = a.store.ExecTx(ctx, func(q *store.Queries) error {
		var txErr error

		newItem, txErr = q.CreateItem(ctx, store.CreateItemParams{
			SellerID:    sellerID,
			Title:       req.Title,
			Description: &req.Description,
			CategoryID:  req.CategoryId,
			Condition:   conditionToString(req.Condition),
			Metadata:    metadata,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Msg("tx: CreateItem failed")
			return txErr
		}
		logger.Debug().Str("item_id", newItem.ID).Msg("tx: item created")

		newImages, txErr = q.CreateItemImages(ctx, store.CreateItemImagesParams{
			ItemID: newItem.ID,
			Urls:   req.ImageUrls,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("item_id", newItem.ID).Msg("tx: CreateItemImages failed")
			return txErr
		}
		logger.Debug().Str("item_id", newItem.ID).Int("image_count", len(newImages)).Msg("tx: item images created")

		newAuction, txErr = q.CreateAuctionAsDraft(ctx, store.CreateAuctionAsDraftParams{
			ItemID:            newItem.ID,
			SellerID:          sellerID,
			AuctionType:       auctionTypeToString(req.Type),
			Currency:          req.StartingPrice.Currency,
			StartingPrice:     req.StartingPrice.AmountMinor,
			ReservePrice:      reservePrice,
			BidIncrement:      req.BidIncrement.AmountMinor,
			StartTime:         req.StartTime.AsTime(),
			EndTime:           req.EndTime.AsTime(),
			SnipeExtensionSec: snipeSec,
			Tags:              req.Tags,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("item_id", newItem.ID).Msg("tx: CreateAuctionAsDraft failed")
			return txErr
		}
		logger.Debug().Str("auction_id", newAuction.ID).Str("status", newAuction.Status).Msg("tx: auction draft created")

		payloadBinary, err := json.Marshal(newAuction)
		if err != nil {
			logger.Error().Err(err).Str("auction_id", newAuction.ID).Msg("tx: failed to marshal outbox payload")
			return err
		}
		outboxEvent, txErr = q.CreateAuctionOutBoxEvent(ctx, store.CreateAuctionOutBoxEventParams{
			AggregateID: newAuction.ID,
			EventType:   "auctions.created",
			Payload:     payloadBinary,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("auction_id", newAuction.ID).Msg("tx: CreateAuctionOutBoxEvent failed")
			return txErr
		}
		logger.Debug().Int64("outbox_id", outboxEvent.ID).Str("event_type", outboxEvent.EventType).Msg("tx: outbox event queued")

		return nil
	})
	if err != nil {
		logger.Error().Err(err).Msg("transaction rolled back")
		return nil, status.Errorf(codes.Internal, "failed to create auction: %v", err)
	}

	logger.Info().
		Str("auction_id", newAuction.ID).
		Str("item_id", newItem.ID).
		Str("status", newAuction.Status).
		Int("image_count", len(newImages)).
		Msg("auction draft created successfully")

	return &auctionV1.CreateAuctionResponse{
		Auction: auctionToProto(newAuction, newItem, newImages),
	}, nil
}

func (a *AuctionServer) UpdateAuction(ctx context.Context, req *auctionV1.UpdateAuctionRequest) (*auctionV1.UpdateAuctionResponse, error) {
	logger := log.With().Str("rpc", "UpdateAuction").Str("auction_id", req.Id).Logger()

	sellerID := callerId(ctx)
	if sellerID == "" {
		logger.Warn().Msg("request missing x-user-id")
		return nil, status.Error(codes.Unauthenticated, "missing caller identity")
	}
	logger = logger.With().Str("seller_id", sellerID).Logger()

	paths := req.UpdateMask.GetPaths()
	if len(paths) == 0 {
		return nil, status.Error(codes.InvalidArgument, "update_mask must have at least one field")
	}
	logger.Info().Strs("fields", paths).Msg("received UpdateAuction request")

	// Build a set for O(1) field lookup
	mask := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		mask[p] = struct{}{}
	}
	has := func(field string) bool { _, ok := mask[field]; return ok }

	// ── item params (nil = keep existing via COALESCE) ────────────────────────
	itemParams := store.UpdateItemFieldsParams{AuctionID: req.Id}
	if has("title") {
		itemParams.Title = &req.Title
	}
	if has("description") {
		itemParams.Description = &req.Description
	}
	if has("category_id") {
		itemParams.CategoryID = &req.CategoryId
	}
	if has("condition") {
		s := conditionToString(req.Condition)
		itemParams.Condition = &s
	}

	// ── auction params (sql.Null* = keep existing via COALESCE) ──────────────
	auctionParams := store.UpdateAuctionDraftParams{ID: req.Id, SellerID: sellerID}
	if has("starting_price") && req.StartingPrice != nil {
		auctionParams.StartingPrice = sql.NullInt64{Int64: req.StartingPrice.AmountMinor, Valid: true}
		auctionParams.Currency = sql.NullString{String: req.StartingPrice.Currency, Valid: true}
	}
	if has("reserve_price") && req.ReservePrice != nil {
		auctionParams.ReservePrice = sql.NullInt64{Int64: req.ReservePrice.AmountMinor, Valid: true}
	}
	if has("bid_increment") && req.BidIncrement != nil {
		auctionParams.BidIncrement = sql.NullInt64{Int64: req.BidIncrement.AmountMinor, Valid: true}
	}
	if has("start_time") && req.StartTime != nil {
		auctionParams.StartTime = sql.NullTime{Time: req.StartTime.AsTime(), Valid: true}
	}
	if has("end_time") && req.EndTime != nil {
		auctionParams.EndTime = sql.NullTime{Time: req.EndTime.AsTime(), Valid: true}
	}
	if has("snipe_extension") && req.SnipeExtension != nil {
		auctionParams.SnipeExtensionSec = sql.NullInt32{Int32: int32(req.SnipeExtension.AsDuration().Seconds()), Valid: true}
	}
	if has("tags") {
		auctionParams.Tags = req.Tags
	}

	var (
		updatedItem    store.Item
		updatedAuction store.Auction
	)

	err := a.store.ExecTx(ctx, func(q *store.Queries) error {
		var txErr error

		updatedItem, txErr = q.UpdateItemFields(ctx, itemParams)
		if txErr != nil {
			logger.Error().Err(txErr).Msg("tx: UpdateItemFields failed")
			return txErr
		}
		logger.Debug().Str("item_id", updatedItem.ID).Msg("tx: item fields updated")

		updatedAuction, txErr = q.UpdateAuctionDraft(ctx, auctionParams)
		if txErr != nil {
			logger.Error().Err(txErr).Msg("tx: UpdateAuctionDraft failed — not a draft or not owner")
			return txErr
		}
		logger.Debug().Str("auction_id", updatedAuction.ID).Msg("tx: auction draft updated")

		return nil
	})
	if err != nil {
		logger.Error().Err(err).Msg("transaction rolled back")
		return nil, status.Errorf(codes.Internal, "failed to update auction: %v", err)
	}

	logger.Info().Strs("fields", paths).Msg("auction draft updated successfully")

	return &auctionV1.UpdateAuctionResponse{
		Auction: auctionToProto(updatedAuction, updatedItem, nil),
	}, nil
}

// PublishAuction — seller clicks "Go Live"
// draft → scheduled (if start_time is future)
// draft → active   (if start_time is now or past)
func (a *AuctionServer) PublishAuction(ctx context.Context, req *auctionV1.PublishAuctionRequest) (*auctionV1.PublishAuctionResponse, error) {
	logger := log.With().Str("rpc", "PublishAuction").Str("auction_id", req.Id).Logger()

	sellerID := callerId(ctx)
	if sellerID == "" {
		logger.Warn().Msg("request missing x-user-id")
		return nil, status.Error(codes.Unauthenticated, "missing caller identity")
	}
	logger = logger.With().Str("seller_id", sellerID).Logger()
	logger.Info().Msg("received PublishAuction request")

	// Fetch current state
	auction, err := a.store.GetAuction(ctx, req.GetId())
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch auction")
		return nil, status.Errorf(codes.Internal, "failed to get auction %s: %v", req.Id, err)
	}
	logger.Debug().Str("current_status", auction.Status).Str("start_time", auction.StartTime.String()).Msg("auction fetched")

	// Guard: must be draft
	if auction.Status != "draft" {
		logger.Warn().Str("current_status", auction.Status).Msg("publish rejected: auction is not a draft")
		return nil, status.Errorf(codes.FailedPrecondition,
			"cannot publish auction in '%s' status, must be 'draft'", auction.Status)
	}

	// Guard: caller must be the owner
	if auction.SellerID != sellerID {
		logger.Warn().Str("owner_id", auction.SellerID).Msg("publish rejected: caller is not the seller")
		return nil, status.Error(codes.PermissionDenied, "only the seller can publish their auction")
	}

	// Determine target status
	newStatus := "scheduled"
	if !auction.StartTime.After(time.Now()) {
		newStatus = "active"
	}
	logger.Debug().Str("new_status", newStatus).Msg("target status determined")

	var updatedStatus store.UpdateAuctionStatusRow

	err = a.store.ExecTx(ctx, func(q *store.Queries) error {
		var txErr error

		// Use q (transactional), not a.store (outside the tx)
		updatedStatus, txErr = q.UpdateAuctionStatus(ctx, store.UpdateAuctionStatusParams{
			Status: newStatus,
			ID:     auction.ID,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("auction_id", auction.ID).Msg("tx: UpdateAuctionStatus failed")
			return fmt.Errorf("status update failed for auction %s: %w", auction.ID, txErr)
		}
		logger.Debug().Str("auction_id", auction.ID).Str("status", updatedStatus.Status).Msg("tx: status updated")

		payload, err := json.Marshal(map[string]any{
			"auction_id":      auction.ID,
			"seller_id":       auction.SellerID,
			"status":          newStatus,
			"auction_type":    auction.AuctionType,
			"currency":        auction.Currency,
			"starting_price":  auction.StartingPrice,
			"reserve_price":   auction.ReservePrice,
			"bid_increment":   auction.BidIncrement,
			"start_time":      auction.StartTime,
			"end_time":        auction.EndTime,
			"snipe_extension": auction.SnipeExtensionSec,
		})
		if err != nil {
			logger.Error().Err(err).Str("auction_id", auction.ID).Msg("tx: failed to marshal outbox payload")
			return err
		}

		_, txErr = q.CreateAuctionOutBoxEvent(ctx, store.CreateAuctionOutBoxEventParams{
			AggregateID: auction.ID,
			EventType:   "auctions.published",
			Payload:     payload,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("auction_id", auction.ID).Msg("tx: CreateAuctionOutBoxEvent failed")
			return txErr
		}
		logger.Debug().Str("auction_id", auction.ID).Str("event_type", "auctions.published").Msg("tx: outbox event queued")

		return nil
	})
	if err != nil {
		logger.Error().Err(err).Msg("transaction rolled back")
		return nil, status.Errorf(codes.Internal, "failed to publish auction: %v", err)
	}

	logger.Info().
		Str("auction_id", auction.ID).
		Str("new_status", updatedStatus.Status).
		Msg("auction published successfully")

	return &auctionV1.PublishAuctionResponse{Auction: auctionStatusToProto(auction, updatedStatus.Status)}, nil
}

// StartAuction — called by the scheduler cron job, NOT by a human.
// scheduled → active when start_time arrives.
func (a *AuctionServer) StartAuction(ctx context.Context, req *auctionV1.StartAuctionRequest) (*auctionV1.StartAuctionResponse, error) {
	logger := log.With().Str("rpc", "StartAuction").Str("auction_id", req.Id).Logger()

	// Guard: internal callers only — must carry x-caller-service-id header
	md, _ := metadata.FromIncomingContext(ctx)
	callerService := ""
	if v := md.Get("x-caller-service-id"); len(v) > 0 {
		callerService = v[0]
	}
	if callerService == "" {
		logger.Warn().Msg("missing x-caller-service-id — request rejected")
		return nil, status.Error(codes.PermissionDenied, "StartAuction is an internal RPC")
	}
	logger = logger.With().Str("caller_service", callerService).Logger()
	logger.Info().Msg("received StartAuction request")

	// Fetch current state
	auction, err := a.store.GetAuction(ctx, req.Id)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch auction")
		return nil, status.Errorf(codes.Internal, "failed to get auction %s: %v", req.Id, err)
	}
	logger.Debug().
		Str("current_status", auction.Status).
		Time("start_time", auction.StartTime).
		Msg("auction fetched")

	// Guard: must be scheduled
	if auction.Status != "scheduled" {
		logger.Warn().Str("current_status", auction.Status).Msg("start rejected: auction is not scheduled")
		return nil, status.Errorf(codes.FailedPrecondition,
			"cannot start auction in '%s' status, must be 'scheduled'", auction.Status)
	}

	// Guard: start_time must have arrived
	if auction.StartTime.After(time.Now()) {
		logger.Warn().Time("start_time", auction.StartTime).Msg("start rejected: start_time has not arrived yet")
		return nil, status.Errorf(codes.FailedPrecondition,
			"auction start_time has not arrived yet (%s)", auction.StartTime.UTC())
	}

	var updatedStatus store.UpdateAuctionStatusRow

	err = a.store.ExecTx(ctx, func(q *store.Queries) error {
		var txErr error

		updatedStatus, txErr = q.UpdateAuctionStatus(ctx, store.UpdateAuctionStatusParams{
			Status: "active",
			ID:     auction.ID,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("auction_id", auction.ID).Msg("tx: UpdateAuctionStatus failed")
			return fmt.Errorf("status update failed for auction %s: %w", auction.ID, txErr)
		}
		logger.Debug().Str("auction_id", auction.ID).Str("status", updatedStatus.Status).Msg("tx: status set to active")

		payload, err := json.Marshal(map[string]any{
			"auction_id":   auction.ID,
			"seller_id":    auction.SellerID,
			"auction_type": auction.AuctionType,
			"currency":     auction.Currency,
			"start_time":   auction.StartTime,
			"end_time":     auction.EndTime,
		})
		if err != nil {
			logger.Error().Err(err).Str("auction_id", auction.ID).Msg("tx: failed to marshal outbox payload")
			return err
		}

		_, txErr = q.CreateAuctionOutBoxEvent(ctx, store.CreateAuctionOutBoxEventParams{
			AggregateID: auction.ID,
			EventType:   "auctions.started",
			Payload:     payload,
		})
		if txErr != nil {
			logger.Error().Err(txErr).Str("auction_id", auction.ID).Msg("tx: CreateAuctionOutBoxEvent failed")
			return txErr
		}
		logger.Debug().Str("auction_id", auction.ID).Str("event_type", "auctions.started").Msg("tx: outbox event queued")

		return nil
	})
	if err != nil {
		logger.Error().Err(err).Msg("transaction rolled back")
		return nil, status.Errorf(codes.Internal, "failed to start auction: %v", err)
	}

	logger.Info().
		Str("auction_id", auction.ID).
		Str("new_status", updatedStatus.Status).
		Msg("auction started successfully")

	return &auctionV1.StartAuctionResponse{Auction: auctionStatusToProto(auction, updatedStatus.Status)}, nil
}

func (a *AuctionServer) RunScheduler(ctx context.Context) {
	logger := log.With().Str("component", "scheduler").Logger()
	ticker := time.NewTicker(30 * time.Second)
	// Outbox cleanup runs less frequently — every 10 minutes
	cleanupTicker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	defer cleanupTicker.Stop()
	logger.Info().Dur("interval", 30*time.Second).Msg("scheduler started")
	for {
		select {
		case <-ctx.Done():
			logger.Info().Msg("scheduler stopping: context cancelled")
			return
		case <-ticker.C:
			logger.Debug().Msg("scheduler tick")
			a.startAllReadyAuction(ctx)
			a.closeAllExpiredAuctions(ctx)
		case <-cleanupTicker.C:
			logger.Debug().Msg("cleanup tick")
			a.removeStaleOutboxEvents(ctx)
		}
	}
}

func (a *AuctionServer) startAllReadyAuction(ctx context.Context) {
	logger := log.With().Str("component", "scheduler").Str("fn", "startAllReadyAuction").Logger()

	readyAuctions, err := a.store.GetStartReadyAuction(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch ready auctions")
		return
	}

	count := len(readyAuctions)
	if count == 0 {
		logger.Debug().Msg("no auctions ready to start")
		return
	}
	logger.Info().Int("count", count).Msg("auctions ready to start")

	// Direct in-process call: populate incoming metadata so StartAuction's guard can read it
	internalCtx := metadata.NewIncomingContext(ctx, metadata.Pairs("x-caller-service-id", "auction-service"))

	for _, auction := range readyAuctions {
		aLogger := logger.With().Str("auction_id", auction.ID).Logger()
		aLogger.Info().Msg("attempting to start auction")

		_, err = a.StartAuction(internalCtx, &auctionV1.StartAuctionRequest{
			Id: auction.ID,
		})
		if err != nil {
			aLogger.Error().Err(err).Msg("failed to start auction — skipping")
			continue
		}
		aLogger.Info().Msg("auction started successfully")
	}
}
func (a *AuctionServer) closeAllExpiredAuctions(ctx context.Context) {
	logger := log.With().Str("component", "scheduler").Str("fn", "closeAllExpiredAuctions").Logger()

	expiredAuctions, err := a.store.GetExpiredAuction(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch expired auctions")
		return
	}

	count := len(expiredAuctions)
	if count == 0 {
		logger.Debug().Msg("no auctions to close")
		return
	}
	logger.Info().Int("count", count).Msg("auctions ready to close")

	internalCtx := metadata.NewIncomingContext(ctx, metadata.Pairs("x-caller-service-id", "auction-service"))

	for _, auction := range expiredAuctions {
		aLogger := logger.With().Str("auction_id", auction.ID).Logger()
		aLogger.Info().Time("end_time", auction.EndTime).Msg("attempting to close expired auction")

		_, err = a.CloseAuction(internalCtx, &auctionV1.CloseAuctionRequest{Id: auction.ID})
		if err != nil {
			aLogger.Error().Err(err).Msg("failed to close auction — skipping")
			continue
		}
		aLogger.Info().Msg("auction closed successfully")
	}
}

func (a *AuctionServer) removeStaleOutboxEvents(ctx context.Context) {
	logger := log.With().Str("component", "scheduler").Str("fn", "removeStaleOutboxEvents").Logger()
	logger.Info().Msg("purging stale outbox events older than 7 days")

	if err := a.store.RemoveStaleAuctionBox(ctx); err != nil {
		logger.Error().Err(err).Msg("failed to purge stale outbox events")
		return
	}
	logger.Info().Msg("stale outbox events purged")
}

func (a *AuctionServer) ExtendAuction(_ context.Context, _ *auctionV1.ExtendAuctionRequest) (*auctionV1.ExtendAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) CloseAuction(_ context.Context, _ *auctionV1.CloseAuctionRequest) (*auctionV1.CloseAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) CancelAuction(_ context.Context, _ *auctionV1.CancelAuctionRequest) (*auctionV1.CancelAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
