package server

import (
	"context"
	"database/sql"
	"errors"

	userV1 "auction.com/user-service/gen/user/v1"
	store "auction.com/user-service/internal/repo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (u *UserServer) GetPreferences(ctx context.Context, req *userV1.GetPreferencesRequest) (*userV1.GetPreferencesResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	prefs, err := u.store.GetUserPreferences(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "preferences not found")
		}
		return nil, status.Error(codes.Internal, "failed to get preferences")
	}

	return &userV1.GetPreferencesResponse{Preferences: preferencesToProto(prefs)}, nil
}

func (u *UserServer) UpdatePreferences(ctx context.Context, req *userV1.UpdatePreferencesRequest) (*userV1.UpdatePreferencesResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	prefs, err := u.store.UpsertUserPreferences(ctx, store.UpsertUserPreferencesParams{
		UserID:              req.UserId,
		OutbidAlerts:        req.OutbidAlerts,
		AuctionEndingAlerts: req.AuctionEndingAlerts,
		PaymentAlerts:       req.PaymentAlerts,
		PreferredChannel:    channelToString(req.PreferredChannel),
		Currency:            req.Currency,
		Timezone:            req.Timezone,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update preferences")
	}

	return &userV1.UpdatePreferencesResponse{Preferences: preferencesToProto(prefs)}, nil
}
