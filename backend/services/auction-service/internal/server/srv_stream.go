package server

import (
	auctionV1 "auction-service/gen/auction/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AuctionServer) WatchAuction(_ *auctionV1.WatchAuctionRequest, _ auctionV1.AuctionService_WatchAuctionServer) error {
	return status.Error(codes.Unimplemented, "not implemented")
}
