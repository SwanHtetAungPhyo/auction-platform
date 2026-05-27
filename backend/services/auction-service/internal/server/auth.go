package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func callerId(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := md.Get("x-user-id"); len(v) > 0 {
		return v[0]
	}
	return ""
}

func callerRole(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := md.Get("x-user-role"); len(v) > 0 {
		return v[0]
	}
	return ""
}

func requireAdmin(ctx context.Context) error {
	if callerRole(ctx) != "admin" {
		return status.Error(codes.PermissionDenied, "admin only")
	}
	return nil
}

func requireSelf(ctx context.Context, targetUserID string) error {
	if callerRole(ctx) == "admin" {
		return nil
	}
	if callerId(ctx) == targetUserID {
		return nil
	}
	return status.Error(codes.PermissionDenied, "access denied")
}
