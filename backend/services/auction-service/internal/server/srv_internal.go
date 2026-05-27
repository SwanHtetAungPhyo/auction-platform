package server

import (
	"context"

	auctionV1 "auction-service/gen/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AuctionServer) UpdateBidCount(_ context.Context, _ *auctionV1.UpdateBidCountRequest) (*auctionV1.UpdateBidCountResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) SetWinner(_ context.Context, _ *auctionV1.SetWinnerRequest) (*auctionV1.SetWinnerResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
