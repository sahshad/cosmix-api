package mapper

import (
	"notification-service/internal/dto"
	"notification-service/internal/models"

	"cosmix/shared/core/utils"
)

func NotificationFromModel(notification models.Notification) dto.NotificationList {
	return dto.NotificationList{
		ID:               notification.ID,
		UserID:           notification.UserID,
		ActorID:          notification.ActorID,
		ActorUsername:    notification.ActorUsername,
		ActorDisplayName: notification.ActorDisplayName,
		ActorAvatarURL:   notification.ActorAvatarURL,
		Type:             notification.Type,
		EntityID:         notification.EntityID,
		EntityType:       notification.EntityType,
		Title:            notification.Title,
		Body:             notification.Body,
		ImageURL:         notification.ImageURL,
		ActionURL:        notification.ActionURL,
		IsRead:           notification.IsRead,
		ReadAt:           utils.FormatPtrOptional(notification.ReadAt),
		CreatedAt:        utils.Format(notification.CreatedAt),
	}
}
