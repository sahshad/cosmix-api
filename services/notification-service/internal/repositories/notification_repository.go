package repositories

import (
	"context"
	"time"

	"cosmix/shared/core/pagination"
	"cosmix/shared/core/utils"

	"notification-service/internal/dto"
	"notification-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	*BaseRepository[models.Notification]
}

func NewNotificationRepository(
	db *gorm.DB,
) *NotificationRepository {
	return &NotificationRepository{
		NewBaseRepository[models.Notification](db),
	}
}

func (repo *NotificationRepository) GetUserNotifications(ctx context.Context, userID uuid.UUID, params pagination.Request) (*dto.UserNotificationsResponse, error) {
	var notifications []models.Notification

	var totalCount int64
	err := repo.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Count(&totalCount).Error
	if err != nil {
		return nil, err
	}

	err = repo.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(int(params.Limit)).
		Offset(int(pagination.Offset(params.Page, params.Limit))).
		Find(&notifications).Error

	if err != nil {
		return nil, err
	}

	totalPages := pagination.TotalPages(totalCount, params.Limit)

	notificationList := utils.Map(notifications, func(n models.Notification) dto.NotificationList {
		return dto.NotificationList{
			ID:               n.ID,
			UserID:           n.UserID,
			ActorID:          n.ActorID,
			ActorUsername:    n.ActorUsername,
			ActorDisplayName: n.ActorDisplayName,
			ActorAvatarURL:   n.ActorAvatarURL,
			Type:             n.Type,
			EntityID:         n.EntityID,
			EntityType:       n.EntityType,
			Title:            n.Title,
			Body:             n.Body,
			ImageURL:         n.ImageURL,
			ActionURL:        n.ActionURL,
			IsRead:           n.IsRead,
			ReadAt:           utils.FormatPtrOptional(n.ReadAt),
			CreatedAt:        utils.Format(n.CreatedAt),
		}
	})

	return &dto.UserNotificationsResponse{Notifications: notificationList, Pagination: pagination.Response{
		Page:       params.Page,
		Limit:      params.Limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}}, nil
}

func (repo *NotificationRepository) GetUnreadCount(userID uuid.UUID) (int64, error) {
	var count int64

	err := repo.db.
		Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Count(&count).Error

	return count, err
}

func (repo *NotificationRepository) MarkAsRead(notificationID uuid.UUID, userID uuid.UUID) error {
	return repo.db.
		Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("is_read", true).Error
}

func (repo *NotificationRepository) MarkAllAsRead(userID uuid.UUID) (int64, error) {
	now := time.Now()
	result := repo.db.
		Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Updates(map[string]any{
			"is_read": true,
			"read_at": now,
		})
	return result.RowsAffected, result.Error
}
