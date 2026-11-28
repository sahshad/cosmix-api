package grpc

import (
	"context"

	"notification-service/internal/dto"
	"notification-service/internal/services"

	"cosmix/shared/core/pagination"

	notificationpb "notification-service/internal/grpc/generated"

	"github.com/google/uuid"
)

type NotificationServer struct {
	notificationpb.UnimplementedNotificationServiceServer
	notificationService *services.NotificationService
}

func NewNotificationServer(
	notificationService *services.NotificationService,
) *NotificationServer {
	return &NotificationServer{
		notificationService: notificationService,
	}
}

func (srv *NotificationServer) HealthCheck(ctx context.Context, req *notificationpb.HealthCheckRequest) (*notificationpb.HealthCheckResponse, error) {
	return &notificationpb.HealthCheckResponse{
		Status: "ok",
	}, nil
}

func (srv *NotificationServer) GetUserNotifications(ctx context.Context, req *notificationpb.GetUserNotificationsRequest) (*notificationpb.UserNotificationsResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	result, err := srv.notificationService.GetUserNotifications(
		ctx,
		userID,
		pagination.Request{
			Page:  int64(req.Page),
			Limit: int64(req.Limit),
		},
	)
	if err != nil {
		return nil, err
	}

	response := &notificationpb.UserNotificationsResponse{
		Pagination: &notificationpb.Pagination{
			TotalCount: uint32(result.Pagination.TotalCount),
			Page:       uint32(result.Pagination.Page),
			Limit:      uint32(result.Pagination.Limit),
			TotalPages: uint32(result.Pagination.TotalPages),
		},
	}

	for _, item := range result.Notifications {
		response.Notifications = append(
			response.Notifications,
			mapNotification(item),
		)
	}

	return response, nil
}

func (srv *NotificationServer) GetUnreadCount(ctx context.Context, req *notificationpb.GetUnreadCountRequest) (*notificationpb.GetUnreadCountResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	count, err := srv.notificationService.GetUnreadCount(userID)
	if err != nil {
		return nil, err
	}

	return &notificationpb.GetUnreadCountResponse{
		Count: uint32(count),
	}, nil
}

func (srv *NotificationServer) MarkAllAsRead(ctx context.Context, req *notificationpb.MarkAllAsReadRequest) (*notificationpb.MarkAllAsReadResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	count, err := srv.notificationService.MarkAllAsRead(userID)
	if err != nil {
		return nil, err
	}

	return &notificationpb.MarkAllAsReadResponse{
		Success: true,
		Count:   uint32(count),
	}, nil
}

func mapNotification(item dto.NotificationList) *notificationpb.Notification {
	var actorID string
	if item.ActorID != nil {
		actorID = item.ActorID.String()
	}

	var entityID string
	if item.EntityID != nil {
		entityID = item.EntityID.String()
	}

	return &notificationpb.Notification{
		Id:               item.ID.String(),
		UserId:           item.UserID.String(),
		ActorId:          &actorID,
		ActorUsername:    item.ActorUsername,
		ActorDisplayName: item.ActorDisplayName,
		ActorAvatarUrl:   item.ActorAvatarURL,
		Type:             item.Type,
		EntityId:         &entityID,
		EntityType:       item.EntityType,
		Title:            item.Title,
		Body:             item.Body,
		ImageUrl:         item.ImageURL,
		ActionUrl:        item.ActionURL,
		IsRead:           item.IsRead,
		ReadAt:           item.ReadAt,
		CreatedAt:        item.CreatedAt,
	}
}
