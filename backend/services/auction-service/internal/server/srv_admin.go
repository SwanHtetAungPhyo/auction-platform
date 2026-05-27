package server

import (
	"context"

	auctionV1 "auction-service/gen/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (a *AuctionServer) FlagAuction(_ context.Context, _ *auctionV1.FlagAuctionRequest) (*auctionV1.FlagAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ListFlaggedAuctions(_ context.Context, _ *auctionV1.ListFlaggedAuctionsRequest) (*auctionV1.ListFlaggedAuctionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ForceCloseAuction(_ context.Context, _ *auctionV1.ForceCloseAuctionRequest) (*auctionV1.ForceCloseAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) RemoveAuction(_ context.Context, _ *auctionV1.RemoveAuctionRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
