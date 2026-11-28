package dto

import (
	"cosmix/shared/core/pagination"

	"github.com/google/uuid"
)

type NotificationList struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	ActorID          *uuid.UUID
	ActorUsername    *string
	ActorDisplayName *string
	ActorAvatarURL   *string
	Type             string
	EntityID         *uuid.UUID
	EntityType       *string
	Title            string
	Body             string
	ImageURL         *string
	ActionURL        *string
	IsRead           bool
	ReadAt           *string
	CreatedAt        string
}

type UserNotificationsResponse struct {
	Notifications []NotificationList
	Pagination    pagination.Response
}
