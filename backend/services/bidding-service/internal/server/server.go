package server

import "bidding-service/internal/repo"

// TODO: after buf generate, add:
//   var _ biddingV1.BiddingServiceServer = (*BiddingServer)(nil)

type BiddingServer struct {
	store *repo.Store
}

func NewBiddingServer(s *repo.Store) *BiddingServer {
	return &BiddingServer{store: s}
}
