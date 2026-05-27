package server

import "notification-service/internal/repo"

// TODO: after buf generate, add:
//   var _ notificationV1.NotificationServiceServer = (*NotificationServer)(nil)

type NotificationServer struct {
	store *repo.Store
}

func NewNotificationServer(s *repo.Store) *NotificationServer {
	return &NotificationServer{store: s}
}
