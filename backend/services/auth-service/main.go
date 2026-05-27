package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"google.golang.org/api/idtoken"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	authv1    "auth-checker/gen/auth/v1"
	sessionv1 "auth-checker/gen/session/v1"
	jwtpkg    "auth-checker/internal/jwt"
	repo      "auth-checker/internal/repo"
	"auth-checker/internal/server"
)

// ── gRPC auth server ──────────────────────────────────────────────────────────

type authServer struct {
	authv1.UnimplementedAuthServiceServer
	db             *sql.DB
	jwt            *jwtpkg.Manager
	googleClientID string
}

func (s *authServer) GoogleLogin(ctx context.Context, req *authv1.GoogleLoginRequest) (*authv1.LoginResponse, error) {
	if req.IdToken == "" {
		return nil, status.Error(codes.InvalidArgument, "id_token required")
	}

	payload, err := idtoken.Validate(ctx, req.IdToken, s.googleClientID)
	if err != nil {
		log.Printf("[auth] google token invalid: %v", err)
		return nil, status.Error(codes.Unauthenticated, "invalid google token")
	}

	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)
	avatar, _ := payload.Claims["picture"].(string)
	googleID := payload.Subject

	if email == "" {
		return nil, status.Error(codes.InvalidArgument, "google token missing email")
	}

	q := repo.New(s.db)

	var avatarPtr, googleIDPtr *string
	if avatar != "" {
		avatarPtr = &avatar
	}
	if googleID != "" {
		googleIDPtr = &googleID
	}

	user, err := q.UpsertGoogleUser(ctx, repo.UpsertGoogleUserParams{
		Email:       email,
		DisplayName: name,
		GoogleID:    googleIDPtr,
		AvatarUrl:   avatarPtr,
	})
	if err != nil {
		log.Printf("[auth] upsert user: %v", err)
		return nil, status.Error(codes.Internal, "could not create user")
	}

	_ = q.GrantDefaultRole(ctx, user.ID)

	roles, _ := q.GetUserRoles(ctx, user.ID)
	role := primaryRole(roles)

	accessToken, err := s.jwt.IssueAccess(user.ID, user.Email, role)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not issue token")
	}

	raw, hash, err := s.jwt.NewRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "could not issue token")
	}

	ua, ip := uaAndIP(ctx)
	_ = q.SaveRefreshToken(ctx, repo.SaveRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		UserAgent: ua,
		IpAddress: ip,
	})

	log.Printf("[auth] google login user=%s email=%s role=%s", user.ID, user.Email, role)
	return &authv1.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: raw,
		ExpiresIn:    900,
		TokenType:    "Bearer",
		UserId:       user.ID,
		Email:        user.Email,
		Role:         role,
	}, nil
}

func (s *authServer) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	q := repo.New(s.db)
	hash := jwtpkg.HashToken(req.RefreshToken)

	row, err := q.GetAndRevokeRefreshToken(ctx, hash)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
	}

	user, err := q.GetUserByID(ctx, row.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, "user not found")
	}

	roles, _ := q.GetUserRoles(ctx, row.UserID)
	role := primaryRole(roles)

	accessToken, _ := s.jwt.IssueAccess(user.ID, user.Email, role)
	raw, newHash, _ := s.jwt.NewRefreshToken()

	ua, ip := uaAndIP(ctx)
	_ = q.SaveRefreshToken(ctx, repo.SaveRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: newHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		UserAgent: ua,
		IpAddress: ip,
	})

	return &authv1.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: raw,
		ExpiresIn:    900,
		UserId:       user.ID,
		Email:        user.Email,
		Role:         role,
	}, nil
}

func (s *authServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	hash := jwtpkg.HashToken(req.RefreshToken)
	_ = repo.New(s.db).RevokeRefreshToken(ctx, hash)
	return &authv1.LogoutResponse{Success: true}, nil
}

func (s *authServer) ValidateToken(_ context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	claims, err := s.jwt.Verify(req.AccessToken)
	if err != nil {
		return &authv1.ValidateTokenResponse{Valid: false}, nil
	}
	exp, _ := claims.GetExpirationTime()
	return &authv1.ValidateTokenResponse{
		Valid:     true,
		UserId:    claims.UserID,
		Email:     claims.Email,
		Role:      claims.Role,
		ExpiresAt: exp.Unix(),
	}, nil
}

// ── HTTP ext_authz handler ────────────────────────────────────────────────────

func extAuthzHandler(mgr *jwtpkg.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if raw == "" {
			log.Println("[ext_authz] DENY — no token")
			http.Error(w, "missing token", http.StatusForbidden)
			return
		}
		claims, err := mgr.Verify(raw)
		if err != nil {
			log.Printf("[ext_authz] DENY — %v", err)
			http.Error(w, "invalid token", http.StatusForbidden)
			return
		}
		w.Header().Set("x-user-id", claims.UserID)
		w.Header().Set("x-user-email", claims.Email)
		w.Header().Set("x-user-role", claims.Role)
		log.Printf("[ext_authz] ALLOW — user=%s role=%s", claims.UserID, claims.Role)
		w.WriteHeader(http.StatusOK)
	}
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	secret := envOr("JWT_SECRET", "change-me-use-32-chars-minimum!!")
	grpcAddr := envOr("GRPC_ADDR", ":50051")
	httpAddr := envOr("HTTP_ADDR", ":8081")
	dbURL := envOr("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/auth?sslmode=disable")
	googleClientID := envOr("GOOGLE_CLIENT_ID", "")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer db.Close()

	for i := range 30 {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for postgres (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("postgres unavailable after 60s: %v", err)
	}
	log.Println("connected to postgres")

	jwtMgr := jwtpkg.NewManager(secret)

	grpcSrv := grpc.NewServer()
	authv1.RegisterAuthServiceServer(grpcSrv, &authServer{
		db:             db,
		jwt:            jwtMgr,
		googleClientID: googleClientID,
	})
	sessionv1.RegisterSessionServiceServer(grpcSrv, server.NewSessionServer(db))
	reflection.Register(grpcSrv)

	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	go func() {
		log.Printf("gRPC listening on %s", grpcAddr)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", extAuthzHandler(jwtMgr))
	httpSrv := &http.Server{Addr: httpAddr, Handler: mux}
	go func() {
		log.Printf("HTTP listening on %s (ext_authz)", httpAddr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down")
	grpcSrv.GracefulStop()
	_ = httpSrv.Close()
}

// ── utilities ─────────────────────────────────────────────────────────────────

func primaryRole(roles []string) string {
	for _, r := range roles {
		if r == "admin" {
			return "admin"
		}
	}
	for _, r := range roles {
		if r == "seller" {
			return "seller"
		}
	}
	return "buyer"
}

// uaAndIP extracts the remote IP from gRPC peer info.
// User-Agent is not propagated in standard gRPC metadata by default,
// so we return nil for ua and let the DB column stay NULL.
func uaAndIP(ctx context.Context) (ua, ip *string) {
	if p, ok := peer.FromContext(ctx); ok {
		addr := p.Addr.String()
		ip = &addr
	}
	return ua, ip
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
