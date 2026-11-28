package grpcmapper

import (
	"cosmix/shared/core/pagination"
	"notification-service/internal/dto"
	notificationpb "notification-service/internal/grpc/generated"
)

func PaginationRequestFromProto(page, limit uint32) pagination.Request {
	return pagination.Request{
		Page:  int64(page),
		Limit: int64(limit),
	}
}

func PaginationToProto(p pagination.Response) *notificationpb.Pagination {
	return &notificationpb.Pagination{
		TotalCount: uint32(p.TotalCount),
		Page:       uint32(p.Page),
		Limit:      uint32(p.Limit),
		TotalPages: uint32(p.TotalPages),
	}
}

func UserNotificationsResponseToProto(result *dto.UserNotificationsResponse) *notificationpb.UserNotificationsResponse {
	response := &notificationpb.UserNotificationsResponse{
		Pagination: PaginationToProto(result.Pagination),
	}
	for _, item := range result.Notifications {
		response.Notifications = append(response.Notifications, NotificationToProto(item))
	}
	return response
}

func NotificationToProto(item dto.NotificationList) *notificationpb.Notification {
	var actorID *string
	if item.ActorID != nil {
		value := item.ActorID.String()
		actorID = &value
	}

	var entityID *string
	if item.EntityID != nil {
		value := item.EntityID.String()
		entityID = &value
	}

	return &notificationpb.Notification{
		Id:               item.ID.String(),
		UserId:           item.UserID.String(),
		ActorId:          actorID,
		ActorUsername:    item.ActorUsername,
		ActorDisplayName: item.ActorDisplayName,
		ActorAvatarUrl:   item.ActorAvatarURL,
		Type:             item.Type,
		EntityId:         entityID,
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
