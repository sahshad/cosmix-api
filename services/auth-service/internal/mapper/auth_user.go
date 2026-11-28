package mapper

import (
	"auth-service/internal/dto"
	"auth-service/internal/models"

	sharedutils "cosmix/shared/core/utils"
)

func AuthUserToLoginDTO(authUser *models.AuthUser) *dto.AuthUserDTO {
	return &dto.AuthUserDTO{
		Email:         authUser.Email,
		IsActive:      authUser.IsActive,
		EmailVerified: authUser.EmailVerified,
		LastLoginAt:   sharedutils.FormatPtr(authUser.LastLoginAt),
		CreatedAt:     sharedutils.Format(authUser.CreatedAt),
		UpdatedAt:     sharedutils.FormatPtr(authUser.UpdatedAt),
	}
}
