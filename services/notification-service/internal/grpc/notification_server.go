package grpc

import (
	"context"

	"notification-service/internal/services"

	notificationpb "notification-service/internal/grpc/generated"
	grpcmapper "notification-service/internal/grpc/mapper"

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
		grpcmapper.PaginationRequestFromProto(req.Page, req.Limit),
	)
	if err != nil {
		return nil, err
	}

	return grpcmapper.UserNotificationsResponseToProto(result), nil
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
