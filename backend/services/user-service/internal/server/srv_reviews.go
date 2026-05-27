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

func (u *UserServer) CreateReview(ctx context.Context, req *userV1.CreateReviewRequest) (*userV1.CreateReviewResponse, error) {
	if req.GetReviewerId() == "" || req.GetRevieweeId() == "" || req.GetAuctionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "reviewer_id, reviewee_id, and auction_id are required")
	}
	if req.GetRating() < 1 || req.GetRating() > 5 {
		return nil, status.Error(codes.InvalidArgument, "rating must be between 1 and 5")
	}
	if err := requireSelf(ctx, req.ReviewerId); err != nil {
		return nil, err
	}

	review, err := u.store.CreateReview(ctx, store.CreateReviewParams{
		ReviewerID: req.ReviewerId,
		RevieweeID: req.RevieweeId,
		AuctionID:  req.AuctionId,
		Rating:     int16(req.Rating),
		Comment:    strPtr(req.Comment),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.AlreadyExists, "review already exists for this auction")
		}
		return nil, status.Error(codes.Internal, "failed to create review")
	}

	if err := u.store.RefreshSellerRating(ctx, req.RevieweeId); err != nil {
		return nil, status.Error(codes.Internal, "failed to refresh seller rating")
	}

	return &userV1.CreateReviewResponse{Review: reviewToProto(review)}, nil
}

func (u *UserServer) GetReviews(ctx context.Context, req *userV1.GetReviewsRequest) (*userV1.GetReviewsResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	offset, size := pageOffsetSize(req.Page, req.PageSize)

	rows, err := u.store.GetReviewsByUser(ctx, store.GetReviewsByUserParams{
		UserID:     req.UserId,
		PageOffset: offset,
		PageSize:   size,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get reviews")
	}

	total, err := u.store.GetReviewsByUserCount(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count reviews")
	}

	reviews := make([]*userV1.Review, 0, len(rows))
	for _, r := range rows {
		reviews = append(reviews, reviewToProto(r))
	}

	return &userV1.GetReviewsResponse{Reviews: reviews, Total: int32(total)}, nil
}

func (u *UserServer) GetUserRating(ctx context.Context, req *userV1.GetUserRatingRequest) (*userV1.GetUserRatingResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	rating, err := u.store.GetUserRating(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user rating")
	}

	return &userV1.GetUserRatingResponse{
		Rating:       rating.Rating,
		TotalReviews: rating.TotalReviews,
	}, nil
}
