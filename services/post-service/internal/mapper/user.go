package mapper

import (
	"cosmix/shared/core/utils"

	"post-service/internal/dto"
	"post-service/internal/models"
)

func UserFromModel(user models.PostUser) dto.User {
	return dto.User{
		ID:          user.UserID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   utils.Deref(user.AvatarURL),
		CreatedAt:   utils.Format(user.CreatedAt),
		UpdatedAt:   utils.FormatPtr(user.UpdatedAt),
	}
}
