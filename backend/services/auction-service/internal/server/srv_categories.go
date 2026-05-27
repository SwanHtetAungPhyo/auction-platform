package server

import (
	"context"

	auctionV1 "auction-service/gen/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AuctionServer) ListCategories(_ context.Context, _ *auctionV1.ListCategoriesRequest) (*auctionV1.ListCategoriesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) GetCategory(_ context.Context, _ *auctionV1.GetCategoryRequest) (*auctionV1.GetCategoryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) GetCategoryPath(_ context.Context, _ *auctionV1.GetCategoryPathRequest) (*auctionV1.GetCategoryPathResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
