package server

import (
	"database/sql"
	"encoding/json"

	auctionV1 "auction-service/gen/auction/v1"
	commonV1 "auction-service/gen/common/v1"
	store "auction-service/internal/repo"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func conditionToString(c auctionV1.ItemCondition) string {
	switch c {
	case auctionV1.ItemCondition_ITEM_CONDITION_NEW:
		return "new"
	case auctionV1.ItemCondition_ITEM_CONDITION_LIKE_NEW:
		return "like_new"
	case auctionV1.ItemCondition_ITEM_CONDITION_GOOD:
		return "good"
	case auctionV1.ItemCondition_ITEM_CONDITION_FAIR:
		return "fair"
	case auctionV1.ItemCondition_ITEM_CONDITION_POOR:
		return "poor"
	default:
		return "new"
	}
}

func auctionTypeToString(t auctionV1.AuctionType) string {
	switch t {
	case auctionV1.AuctionType_AUCTION_TYPE_ENGLISH:
		return "english"
	case auctionV1.AuctionType_AUCTION_TYPE_DUTCH:
		return "dutch"
	case auctionV1.AuctionType_AUCTION_TYPE_SEALED:
		return "sealed"
	case auctionV1.AuctionType_AUCTION_TYPE_VICKREY:
		return "vickrey"
	default:
		return "english"
	}
}

func auctionTypeFromString(s string) auctionV1.AuctionType {
	switch s {
	case "english":
		return auctionV1.AuctionType_AUCTION_TYPE_ENGLISH
	case "dutch":
		return auctionV1.AuctionType_AUCTION_TYPE_DUTCH
	case "sealed":
		return auctionV1.AuctionType_AUCTION_TYPE_SEALED
	case "vickrey":
		return auctionV1.AuctionType_AUCTION_TYPE_VICKREY
	default:
		return auctionV1.AuctionType_AUCTION_TYPE_UNSPECIFIED
	}
}

func auctionStatusFromString(s string) auctionV1.AuctionStatus {
	switch s {
	case "draft":
		return auctionV1.AuctionStatus_AUCTION_STATUS_DRAFT
	case "scheduled":
		return auctionV1.AuctionStatus_AUCTION_STATUS_SCHEDULED
	case "active":
		return auctionV1.AuctionStatus_AUCTION_STATUS_ACTIVE
	case "closing":
		return auctionV1.AuctionStatus_AUCTION_STATUS_CLOSING
	case "closed":
		return auctionV1.AuctionStatus_AUCTION_STATUS_CLOSED
	case "cancelled":
		return auctionV1.AuctionStatus_AUCTION_STATUS_CANCELLED
	default:
		return auctionV1.AuctionStatus_AUCTION_STATUS_UNSPECIFIED
	}
}

func conditionFromString(s string) auctionV1.ItemCondition {
	switch s {
	case "new":
		return auctionV1.ItemCondition_ITEM_CONDITION_NEW
	case "like_new":
		return auctionV1.ItemCondition_ITEM_CONDITION_LIKE_NEW
	case "good":
		return auctionV1.ItemCondition_ITEM_CONDITION_GOOD
	case "fair":
		return auctionV1.ItemCondition_ITEM_CONDITION_FAIR
	case "poor":
		return auctionV1.ItemCondition_ITEM_CONDITION_POOR
	default:
		return auctionV1.ItemCondition_ITEM_CONDITION_UNSPECIFIED
	}
}

func metadataToJSON(m map[string]string) (*json.RawMessage, error) {
	if len(m) == 0 {
		raw := json.RawMessage("{}")
		return &raw, nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	raw := json.RawMessage(b)
	return &raw, nil
}

func nullInt64ToMoney(n sql.NullInt64, currency string) *commonV1.Money {
	if !n.Valid {
		return nil
	}
	return &commonV1.Money{AmountMinor: n.Int64, Currency: currency}
}

func itemImagesToProto(images []store.ItemImage) []*auctionV1.ItemImage {
	out := make([]*auctionV1.ItemImage, len(images))
	for i, img := range images {
		out[i] = &auctionV1.ItemImage{
			Id:        img.ID,
			ItemId:    img.ItemID,
			Url:       img.Url,
			SortOrder: int32(img.SortOrder),
		}
	}
	return out
}

func itemToProto(item store.Item, images []store.ItemImage) *auctionV1.Item {
	var desc string
	if item.Description != nil {
		desc = *item.Description
	}
	return &auctionV1.Item{
		Id:          item.ID,
		SellerId:    item.SellerID,
		Title:       item.Title,
		Description: desc,
		CategoryId:  item.CategoryID,
		Condition:   conditionFromString(item.Condition),
		Images:      itemImagesToProto(images),
		CreatedAt:   timestamppb.New(item.CreatedAt),
		UpdatedAt:   timestamppb.New(item.UpdatedAt),
	}
}

// auctionStatusToProto builds a minimal Auction proto from a fetched row + an
// updated status string, avoiding a second DB round-trip after a status change.
func auctionStatusToProto(a store.Auction, newStatus string) *auctionV1.Auction {
	a.Status = newStatus
	return auctionToProto(a, store.Item{}, nil)
}

func auctionToProto(a store.Auction, item store.Item, images []store.ItemImage) *auctionV1.Auction {
	out := &auctionV1.Auction{
		Id:           a.ID,
		ItemId:       a.ItemID,
		SellerId:     a.SellerID,
		Type:         auctionTypeFromString(a.AuctionType),
		Status:       auctionStatusFromString(a.Status),
		StartingPrice: &commonV1.Money{AmountMinor: a.StartingPrice, Currency: a.Currency},
		BidIncrement:  &commonV1.Money{AmountMinor: a.BidIncrement, Currency: a.Currency},
		ReservePrice:  nullInt64ToMoney(a.ReservePrice, a.Currency),
		CurrentPrice:  nullInt64ToMoney(a.CurrentPrice, a.Currency),
		BidCount:      a.BidCount,
		StartTime:     timestamppb.New(a.StartTime),
		EndTime:       timestamppb.New(a.EndTime),
		Tags:          a.Tags,
		Item:          itemToProto(item, images),
		Audit: &commonV1.AuditMetadata{
			CreatedBy: a.SellerID,
			CreatedAt: timestamppb.New(a.CreatedAt),
			UpdatedBy: a.SellerID,
			UpdatedAt: timestamppb.New(a.UpdatedAt),
		},
	}
	if a.WinnerID != nil {
		out.WinnerId = *a.WinnerID
	}
	if a.FinalPrice.Valid {
		out.FinalPrice = &commonV1.Money{AmountMinor: a.FinalPrice.Int64, Currency: a.Currency}
	}
	if a.ReserveMet.Valid {
		out.ReserveMet = a.ReserveMet.Bool
	}
	return out
}
