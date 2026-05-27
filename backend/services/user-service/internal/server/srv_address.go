package server

import (
	"context"
	"database/sql"
	"errors"

	userV1 "auction.com/user-service/gen/user/v1"
	store "auction.com/user-service/internal/repo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (u *UserServer) AddAddress(ctx context.Context, req *userV1.AddAddressRequest) (*userV1.AddAddressResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetLine1() == "" || req.GetCity() == "" || req.GetPostalCode() == "" || req.GetCountry() == "" {
		return nil, status.Error(codes.InvalidArgument, "line1, city, postal_code, and country are required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	addr, err := u.store.AddAddress(ctx, store.AddAddressParams{
		UserID:     req.UserId,
		Label:      addressTypeToLabel(req.Type),
		Line1:      req.Line1,
		Line2:      strPtr(req.Line2),
		City:       req.City,
		State:      strPtr(req.State),
		PostalCode: req.PostalCode,
		Country:    req.Country,
		IsDefault:  req.IsDefault,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to add address")
	}

	return &userV1.AddAddressResponse{Address: addressToProto(addr)}, nil
}

func (u *UserServer) UpdateAddress(ctx context.Context, req *userV1.UpdateAddressRequest) (*userV1.UpdateAddressResponse, error) {
	if req.GetUserId() == "" || req.GetAddressId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and address_id are required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	addr, err := u.store.UpdateAddress(ctx, store.UpdateAddressParams{
		AddressID:  req.AddressId,
		UserID:     req.UserId,
		Line1:      req.Line1,
		Line2:      strPtr(req.Line2),
		City:       req.City,
		State:      strPtr(req.State),
		PostalCode: req.PostalCode,
		Country:    req.Country,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "address not found")
		}
		return nil, status.Error(codes.Internal, "failed to update address")
	}

	return &userV1.UpdateAddressResponse{Address: addressToProto(addr)}, nil
}

func (u *UserServer) DeleteAddress(ctx context.Context, req *userV1.DeleteAddressRequest) (*userV1.DeleteAddressResponse, error) {
	if req.GetUserId() == "" || req.GetAddressId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and address_id are required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	if err := u.store.DeleteAddress(ctx, store.DeleteAddressParams{
		AddressID: req.AddressId,
		UserID:    req.UserId,
	}); err != nil {
		return nil, status.Error(codes.Internal, "failed to delete address")
	}

	return &userV1.DeleteAddressResponse{Success: true}, nil
}

func (u *UserServer) ListAddresses(ctx context.Context, req *userV1.ListAddressesRequest) (*userV1.ListAddressesResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	rows, err := u.store.ListAddresses(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list addresses")
	}

	addrs := make([]*userV1.Address, 0, len(rows))
	for _, r := range rows {
		addrs = append(addrs, addressToProto(r))
	}

	return &userV1.ListAddressesResponse{Addresses: addrs}, nil
}

func (u *UserServer) SetDefaultAddress(ctx context.Context, req *userV1.SetDefaultAddressRequest) (*userV1.SetDefaultAddressResponse, error) {
	if req.GetUserId() == "" || req.GetAddressId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and address_id are required")
	}
	if err := requireSelf(ctx, req.UserId); err != nil {
		return nil, err
	}

	var addr store.Address
	err := u.store.ExecTx(ctx, func(q *store.Queries) error {
		if err := q.UnsetDefaultAddresses(ctx, req.UserId); err != nil {
			return err
		}
		var txErr error
		addr, txErr = q.SetDefaultAddress(ctx, store.SetDefaultAddressParams{
			AddressID: req.AddressId,
			UserID:    req.UserId,
		})
		return txErr
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "address not found")
		}
		return nil, status.Error(codes.Internal, "failed to set default address")
	}

	return &userV1.SetDefaultAddressResponse{Address: addressToProto(addr)}, nil
}
