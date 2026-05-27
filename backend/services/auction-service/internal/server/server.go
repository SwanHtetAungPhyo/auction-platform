package server

import (
	auctionV1 "auction-service/gen/auction/v1"
	userV1 "auction-service/gen/user/v1"
	store "auction-service/internal/repo"
)

var _ auctionV1.AuctionServiceServer = (*AuctionServer)(nil)

type AuctionServer struct {
	auctionV1.UnimplementedAuctionServiceServer
	store      *store.Store
	userClient userV1.UserServiceClient
}

func NewAuctionServer(s *store.Store, userClient userV1.UserServiceClient) *AuctionServer {
	return &AuctionServer{store: s, userClient: userClient}
}
