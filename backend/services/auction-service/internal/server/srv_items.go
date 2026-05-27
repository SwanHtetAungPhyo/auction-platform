package server

import (
	"context"

	auctionV1 "auction-service/gen/auction/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (a *AuctionServer) AddItem(_ context.Context, _ *auctionV1.AddItemRequest) (*auctionV1.AddItemResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) UpdateItem(_ context.Context, _ *auctionV1.UpdateItemRequest) (*auctionV1.UpdateItemResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) AddItemImages(_ context.Context, _ *auctionV1.AddItemImagesRequest) (*auctionV1.AddItemImagesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) RemoveItemImage(_ context.Context, _ *auctionV1.RemoveItemImageRequest) (*emptypb.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (a *AuctionServer) ReorderItemImages(_ context.Context, _ *auctionV1.ReorderItemImagesRequest) (*auctionV1.ReorderItemImagesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented")
}
