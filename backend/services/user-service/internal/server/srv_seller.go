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

func (u *UserServer) GetSellerProfile(ctx context.Context, req *userV1.GetSellerProfileRequest) (*userV1.GetSellerProfileResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	sp, err := u.store.GetSellerProfile(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "seller profile not found")
		}
		return nil, status.Error(codes.Internal, "failed to get seller profile")
	}

	rating, err := u.store.GetUserRating(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get rating")
	}

	return &userV1.GetSellerProfileResponse{
		Profile: sellerProfileToProto(sp, rating.TotalReviews),
	}, nil
}

func (u *UserServer) RequestSellerVerification(ctx context.Context, req *userV1.RequestSellerVerificationRequest) (*userV1.RequestSellerVerificationResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetBusinessName() == "" {
		return nil, status.Error(codes.InvalidArgument, "business_name is required")
	}
	if req.GetGovIdHash() == "" {
		return nil, status.Error(codes.InvalidArgument, "gov_id_hash is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	sp, err := u.store.UpsertSellerProfile(ctx, store.UpsertSellerProfileParams{
		UserID:           req.UserId,
		BusinessName:     strPtr(req.BusinessName),
		Bio:              strPtr(req.Bio),
		GovernmentIDHash: strPtr(req.GovIdHash),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to submit verification")
	}

	return &userV1.RequestSellerVerificationResponse{
		Profile: sellerProfileToProto(sp, 0),
	}, nil
}

func (u *UserServer) ApproveVerification(ctx context.Context, req *userV1.ApproveVerificationRequest) (*userV1.ApproveVerificationResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	var sp store.SellerProfile
	err := u.store.ExecTx(ctx, func(q *store.Queries) error {
		var txErr error
		sp, txErr = q.ApproveSellerVerification(ctx, req.UserId)
		if txErr != nil {
			return txErr
		}
		return q.GrantSellerRole(ctx, req.UserId)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "seller profile not found")
		}
		return nil, status.Error(codes.Internal, "failed to approve verification")
	}

	return &userV1.ApproveVerificationResponse{
		Profile: sellerProfileToProto(sp, 0),
	}, nil
}

func (u *UserServer) RejectVerification(ctx context.Context, req *userV1.RejectVerificationRequest) (*userV1.RejectVerificationResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	sp, err := u.store.RejectSellerVerification(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "seller profile not found")
		}
		return nil, status.Error(codes.Internal, "failed to reject verification")
	}

	return &userV1.RejectVerificationResponse{
		Profile: sellerProfileToProto(sp, 0),
	}, nil
}
