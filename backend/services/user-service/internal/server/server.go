package server

import (
	userV1 "auction.com/user-service/gen/user/v1"
	"auction.com/user-service/internal/repo"
)

var _ userV1.UserServiceServer = (*UserServer)(nil)

type UserServer struct {
	store *store.Store
}

func NewUserServer(s *store.Store) *UserServer {
	return &UserServer{store: s}
}

func (u *UserServer) mustEmbedUnimplementedUserServiceServer() {}
