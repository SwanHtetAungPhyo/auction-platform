package server

import (
	"context"

	auctionV1 "auction-service/gen/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AuctionServer) GetAuction(_ context.Context, _ *auctionV1.GetAuctionRequest) (*auctionV1.GetAuctionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) GetAuctionSummary(_ context.Context, _ *auctionV1.GetAuctionSummaryRequest) (*auctionV1.GetAuctionSummaryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ListAuctions(_ context.Context, _ *auctionV1.ListAuctionsRequest) (*auctionV1.ListAuctionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ListAuctionsBySeller(_ context.Context, _ *auctionV1.ListAuctionsBySellerRequest) (*auctionV1.ListAuctionsBySellerResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ListEndingSoon(_ context.Context, _ *auctionV1.ListEndingSoonRequest) (*auctionV1.ListEndingSoonResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ListRecentlyClosed(_ context.Context, _ *auctionV1.ListRecentlyClosedRequest) (*auctionV1.ListRecentlyClosedResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) BatchGetAuctions(_ context.Context, _ *auctionV1.BatchGetAuctionsRequest) (*auctionV1.BatchGetAuctionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
