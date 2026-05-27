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

func (u *UserServer) SuspendUser(ctx context.Context, req *userV1.SuspendUserRequest) (*userV1.SuspendUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	row, err := u.store.SuspendUser(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to suspend user")
	}

	return &userV1.SuspendUserResponse{User: userToProto(row)}, nil
}

func (u *UserServer) ReactivateUser(ctx context.Context, req *userV1.ReactivateUserRequest) (*userV1.ReactivateUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	row, err := u.store.ReactivateUser(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to reactivate user")
	}

	return &userV1.ReactivateUserResponse{User: userToProto(row)}, nil
}

func (u *UserServer) ListFlaggedUsers(ctx context.Context, req *userV1.ListFlaggedUsersRequest) (*userV1.ListFlaggedUsersResponse, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	offset, size := pageOffsetSize(req.Page, req.PageSize)

	rows, err := u.store.ListFlaggedUsers(ctx, store.ListFlaggedUsersParams{
		PageOffset: offset,
		PageSize:   size,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list flagged users")
	}

	total, err := u.store.ListFlaggedUsersCount(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count flagged users")
	}

	users := make([]*userV1.User, 0, len(rows))
	for _, r := range rows {
		users = append(users, userToProto(r))
	}

	return &userV1.ListFlaggedUsersResponse{Users: users, Total: int32(total)}, nil
}
