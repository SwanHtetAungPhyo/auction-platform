package server

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sessionv1 "auth-checker/gen/session/v1"
	store "auth-checker/internal/repo"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SessionServer struct {
	sessionv1.UnimplementedSessionServiceServer
	db *sql.DB
}

func NewSessionServer(db *sql.DB) *SessionServer {
	return &SessionServer{db: db}
}

func (s *SessionServer) ListSessions(ctx context.Context, req *sessionv1.ListSessionsRequest) (*sessionv1.ListSessionsResponse, error) {
	if err := requireSelfOrAdmin(ctx, req.UserId); err != nil {
		return nil, err
	}

	rows, err := store.New(s.db).ListActiveSessions(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list sessions")
	}

	sessions := make([]*sessionv1.Session, 0, len(rows))
	for _, r := range rows {
		sessions = append(sessions, toProtoSession(r.ID, r.UserID, r.UserAgent, r.IpAddress, r.CreatedAt, r.LastSeen, r.ExpiresAt))
	}
	return &sessionv1.ListSessionsResponse{Sessions: sessions}, nil
}

func (s *SessionServer) GetSession(ctx context.Context, req *sessionv1.GetSessionRequest) (*sessionv1.GetSessionResponse, error) {
	if err := requireSelfOrAdmin(ctx, req.UserId); err != nil {
		return nil, err
	}

	r, err := store.New(s.db).GetSession(ctx, store.GetSessionParams{
		ID:     req.SessionId,
		UserID: req.UserId,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "session not found")
		}
		return nil, status.Error(codes.Internal, "could not get session")
	}

	return &sessionv1.GetSessionResponse{
		Session: toProtoSession(r.ID, r.UserID, r.UserAgent, r.IpAddress, r.CreatedAt, r.LastSeen, r.ExpiresAt),
	}, nil
}

func (s *SessionServer) RevokeSession(ctx context.Context, req *sessionv1.RevokeSessionRequest) (*sessionv1.RevokeSessionResponse, error) {
	if err := requireSelfOrAdmin(ctx, req.UserId); err != nil {
		return nil, err
	}

	_, err := store.New(s.db).RevokeSessionByID(ctx, store.RevokeSessionByIDParams{
		ID:     req.SessionId,
		UserID: req.UserId,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "session not found or already revoked")
		}
		return nil, status.Error(codes.Internal, "could not revoke session")
	}
	return &sessionv1.RevokeSessionResponse{Success: true}, nil
}

func (s *SessionServer) RevokeOtherSessions(ctx context.Context, req *sessionv1.RevokeOtherSessionsRequest) (*sessionv1.RevokeOtherSessionsResponse, error) {
	if err := requireSelfOrAdmin(ctx, req.UserId); err != nil {
		return nil, err
	}

	n, err := store.New(s.db).RevokeOtherSessions(ctx, store.RevokeOtherSessionsParams{
		UserID: req.UserId,
		ID:     req.CurrentSessionId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "could not revoke sessions")
	}
	return &sessionv1.RevokeOtherSessionsResponse{RevokedCount: int32(n)}, nil
}

func (s *SessionServer) RevokeAllSessions(ctx context.Context, req *sessionv1.RevokeAllSessionsRequest) (*sessionv1.RevokeAllSessionsResponse, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}

	n, err := store.New(s.db).RevokeAllSessionsByUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not revoke all sessions")
	}
	return &sessionv1.RevokeAllSessionsResponse{RevokedCount: int32(n)}, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func toProtoSession(id, userID string, userAgent, ipAddress *string, createdAt, lastSeen, expiresAt time.Time) *sessionv1.Session {
	s := &sessionv1.Session{
		SessionId: id,
		UserId:    userID,
		Status:    sessionv1.SessionStatus_SESSION_STATUS_ACTIVE,
		CreatedAt: timestamppb.New(createdAt),
		LastSeen:  timestamppb.New(lastSeen),
		ExpiresAt: timestamppb.New(expiresAt),
	}
	if userAgent != nil {
		s.UserAgent = *userAgent
		s.DeviceHint = *userAgent
	}
	if ipAddress != nil {
		s.IpAddress = *ipAddress
	}
	return s
}

// requireSelfOrAdmin checks that the caller's x-user-id matches targetUserID,
// or that the caller has the admin role — both injected by the Envoy gateway.
func requireSelfOrAdmin(ctx context.Context, targetUserID string) error {
	md, _ := metadata.FromIncomingContext(ctx)
	callerID := firstMD(md, "x-user-id")
	if callerID == "" {
		return status.Error(codes.Unauthenticated, "missing caller identity")
	}
	if callerID == targetUserID || firstMD(md, "x-user-role") == "admin" {
		return nil
	}
	return status.Error(codes.PermissionDenied, "access denied")
}

func requireAdmin(ctx context.Context) error {
	md, _ := metadata.FromIncomingContext(ctx)
	if firstMD(md, "x-user-role") != "admin" {
		return status.Error(codes.PermissionDenied, "admin only")
	}
	return nil
}

func firstMD(md metadata.MD, key string) string {
	if vals := md.Get(key); len(vals) > 0 {
		return vals[0]
	}
	return ""
}

// PeerIP extracts the remote address from the gRPC peer — used by the auth
// server when creating a new session on login/refresh.
func PeerIP(ctx context.Context) string {
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return ""
}
