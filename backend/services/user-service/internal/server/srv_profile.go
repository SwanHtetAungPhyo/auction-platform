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

func (u *UserServer) GetUser(ctx context.Context, req *userV1.GetUserRequest) (*userV1.GetUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	row, err := u.store.GetUserById(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	return &userV1.GetUserResponse{User: userToProto(row)}, nil
}

func (u *UserServer) UpdateUser(ctx context.Context, req *userV1.UpdateUserRequest) (*userV1.UpdateUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	row, err := u.store.UpdateUser(ctx, store.UpdateUserParams{
		UserID:      req.UserId,
		DisplayName: req.DisplayName,
		AvatarUrl:   req.AvatarUrl,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	return &userV1.UpdateUserResponse{User: userToProto(row)}, nil
}

func (u *UserServer) DeleteUser(ctx context.Context, req *userV1.DeleteUserRequest) (*userV1.DeleteUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	if err := u.store.DeleteUser(ctx, req.UserId); err != nil {
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	return &userV1.DeleteUserResponse{Success: true}, nil
}

func (u *UserServer) BatchGetUsers(ctx context.Context, req *userV1.BatchGetUsersRequest) (*userV1.BatchGetUsersResponse, error) {
	if len(req.GetUserIds()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_ids is required")
	}

	rows, err := u.store.BatchGetUsers(ctx, req.UserIds)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get users")
	}

	users := make([]*userV1.User, 0, len(rows))
	for _, r := range rows {
		users = append(users, userToProto(r))
	}

	return &userV1.BatchGetUsersResponse{Users: users}, nil
}

func (u *UserServer) SearchUsers(ctx context.Context, req *userV1.SearchUsersRequest) (*userV1.SearchUsersResponse, error) {
	offset, size := pageOffsetSize(req.Page, req.PageSize)

	rows, err := u.store.SearchUsers(ctx, store.SearchUsersParams{
		Query:      strPtr(req.Query),
		PageOffset: offset,
		PageSize:   size,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to search users")
	}

	total, err := u.store.SearchUsersCount(ctx, strPtr(req.Query))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count users")
	}

	users := make([]*userV1.User, 0, len(rows))
	for _, r := range rows {
		users = append(users, userToProto(r))
	}

	return &userV1.SearchUsersResponse{Users: users, Total: int32(total)}, nil
}

func (u *UserServer) CheckEmailExists(ctx context.Context, req *userV1.CheckEmailExistsRequest) (*userV1.CheckEmailExistsResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	exists, err := u.store.CheckEmailExists(ctx, req.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to check email")
	}

	return &userV1.CheckEmailExistsResponse{Exists: exists}, nil
}
