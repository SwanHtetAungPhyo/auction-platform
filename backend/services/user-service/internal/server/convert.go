package server

import (
	"database/sql"
	"strconv"

	userV1 "auction.com/user-service/gen/user/v1"
	store "auction.com/user-service/internal/repo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ── User ─────────────────────────────────────────────────────────────────────

func userToProto(u store.User) *userV1.User {
	p := &userV1.User{
		Id:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Active:      u.Active,
		CreatedAt:   timestamppb.New(u.CreatedAt),
		UpdatedAt:   timestamppb.New(u.UpdatedAt),
	}
	if u.AvatarUrl != nil {
		p.AvatarUrl = *u.AvatarUrl
	}
	return p
}

// ── Address ───────────────────────────────────────────────────────────────────

func addressToProto(a store.Address) *userV1.Address {
	p := &userV1.Address{
		Id:         a.ID,
		UserId:     a.UserID,
		Type:       labelToAddressType(a.Label),
		Line1:      a.Line1,
		City:       a.City,
		PostalCode: a.PostalCode,
		Country:    a.Country,
		IsDefault:  a.IsDefault,
	}
	if a.Line2 != nil {
		p.Line2 = *a.Line2
	}
	if a.State != nil {
		p.State = *a.State
	}
	return p
}

func addressTypeToLabel(t userV1.AddressType) *string {
	var s string
	switch t {
	case userV1.AddressType_ADDRESS_TYPE_BILLING:
		s = "billing"
	case userV1.AddressType_ADDRESS_TYPE_SHIPPING:
		s = "shipping"
	default:
		return nil
	}
	return &s
}

func labelToAddressType(label *string) userV1.AddressType {
	if label == nil {
		return userV1.AddressType_ADDRESS_TYPE_UNSPECIFIED
	}
	switch *label {
	case "billing":
		return userV1.AddressType_ADDRESS_TYPE_BILLING
	case "shipping":
		return userV1.AddressType_ADDRESS_TYPE_SHIPPING
	default:
		return userV1.AddressType_ADDRESS_TYPE_UNSPECIFIED
	}
}

// ── SellerProfile ─────────────────────────────────────────────────────────────

func sellerProfileToProto(sp store.SellerProfile, totalReviews int32) *userV1.SellerProfile {
	p := &userV1.SellerProfile{
		UserId:             sp.UserID,
		VerificationStatus: verificationStatusToProto(sp.VerificationStatus),
		Rating:             nullStringToFloat64(sp.Rating),
		TotalReviews:       totalReviews,
	}
	if sp.BusinessName != nil {
		p.BusinessName = *sp.BusinessName
	}
	if sp.Bio != nil {
		p.Bio = *sp.Bio
	}
	if sp.VerifiedAt.Valid {
		p.VerifiedAt = timestamppb.New(sp.VerifiedAt.Time)
	}
	return p
}

func verificationStatusToProto(s string) userV1.VerificationStatus {
	switch s {
	case "pending":
		return userV1.VerificationStatus_VERIFICATION_STATUS_PENDING
	case "verified":
		return userV1.VerificationStatus_VERIFICATION_STATUS_VERIFIED
	case "rejected":
		return userV1.VerificationStatus_VERIFICATION_STATUS_REJECTED
	default:
		return userV1.VerificationStatus_VERIFICATION_STATUS_UNSPECIFIED
	}
}

// ── UserPreferences ───────────────────────────────────────────────────────────

func preferencesToProto(p store.UserPreference) *userV1.UserPreferences {
	return &userV1.UserPreferences{
		UserId:              p.UserID,
		OutbidAlerts:        p.OutbidAlerts,
		AuctionEndingAlerts: p.AuctionEndingAlerts,
		PaymentAlerts:       p.PaymentAlerts,
		PreferredChannel:    channelToProto(p.PreferredChannel),
		Currency:            p.Currency,
		Timezone:            p.Timezone,
	}
}

func channelToProto(s string) userV1.NotificationChannel {
	switch s {
	case "email":
		return userV1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL
	case "sms":
		return userV1.NotificationChannel_NOTIFICATION_CHANNEL_SMS
	case "push":
		return userV1.NotificationChannel_NOTIFICATION_CHANNEL_PUSH
	default:
		return userV1.NotificationChannel_NOTIFICATION_CHANNEL_EMAIL
	}
}

func channelToString(c userV1.NotificationChannel) string {
	switch c {
	case userV1.NotificationChannel_NOTIFICATION_CHANNEL_SMS:
		return "sms"
	case userV1.NotificationChannel_NOTIFICATION_CHANNEL_PUSH:
		return "push"
	default:
		return "email"
	}
}

// ── Review ────────────────────────────────────────────────────────────────────

func reviewToProto(r store.Review) *userV1.Review {
	p := &userV1.Review{
		Id:         r.ID,
		ReviewerId: r.ReviewerID,
		RevieweeId: r.RevieweeID,
		AuctionId:  r.AuctionID,
		Rating:     int32(r.Rating),
		CreatedAt:  timestamppb.New(r.CreatedAt),
	}
	if r.Comment != nil {
		p.Comment = *r.Comment
	}
	return p
}

// ── Pagination ────────────────────────────────────────────────────────────────

func pageOffsetSize(page, pageSize int32) (offset, size int32) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 1 {
		return 0, pageSize
	}
	return (page - 1) * pageSize, pageSize
}

// ── Misc helpers ──────────────────────────────────────────────────────────────

func nullStringToFloat64(ns sql.NullString) float64 {
	if !ns.Valid {
		return 0
	}
	f, _ := strconv.ParseFloat(ns.String, 64)
	return f
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
