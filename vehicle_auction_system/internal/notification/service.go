package notification

import (
	"context"

	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	Create(ctx context.Context, req *CreateNotificationRequest) error
	GetNotifications(ctx context.Context, userID string, req *NotificationListRequest) ([]NotificationResponse, int64, error)
	MarkAsRead(ctx context.Context, id, userID string) error
	MarkAllAsRead(ctx context.Context, userID string) error
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req *CreateNotificationRequest) error {
	notification := &Notification{
		UserID:  req.UserID,
		Title:   req.Title,
		Message: req.Message,
		Type:    req.Type,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		logger.Log.Errorf("Failed to create notification: %v", err)
		return appErrors.ErrInternalServer
	}

	return nil
}

func (s *service) GetNotifications(ctx context.Context, userID string, req *NotificationListRequest) ([]NotificationResponse, int64, error) {
	notifications, total, err := s.repo.GetByUserID(ctx, userID, req)
	if err != nil {
		logger.Log.Errorf("Failed to get notifications: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []NotificationResponse
	for _, n := range notifications {
		responses = append(responses, *ToNotificationResponse(&n))
	}

	return responses, total, nil
}

func (s *service) MarkAsRead(ctx context.Context, id, userID string) error {
	if err := s.repo.MarkAsRead(ctx, id, userID); err != nil {
		logger.Log.Errorf("Failed to mark notification as read: %v", err)
		return appErrors.ErrInternalServer
	}
	return nil
}

func (s *service) MarkAllAsRead(ctx context.Context, userID string) error {
	if err := s.repo.MarkAllAsRead(ctx, userID); err != nil {
		logger.Log.Errorf("Failed to mark all notifications as read: %v", err)
		return appErrors.ErrInternalServer
	}
	return nil
}

func (s *service) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	count, err := s.repo.GetUnreadCount(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get unread count: %v", err)
		return 0, appErrors.ErrInternalServer
	}
	return count, nil
}
