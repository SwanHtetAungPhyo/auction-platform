package server

import "payment-service/internal/repo"

// TODO: after buf generate, add:
//   var _ paymentV1.PaymentServiceServer = (*PaymentServer)(nil)

type PaymentServer struct {
	store *repo.Store
}

func NewPaymentServer(s *repo.Store) *PaymentServer {
	return &PaymentServer{store: s}
}
