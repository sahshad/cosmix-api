package mapper

import (
	"user-service/internal/dto"
	"user-service/internal/models"

	"cosmix/shared/core/utils"
)

func UserProfileResponseFromModel(profile *models.User, isFollowing bool) *dto.UserProfileResponse {
	return &dto.UserProfileResponse{
		User: dto.UserResponse{
			UserID:         profile.UserID,
			DisplayName:    profile.DisplayName,
			Username:       profile.Username,
			Email:          profile.Email,
			IsPrivate:      profile.IsPrivate,
			IsVerified:     profile.IsVerified,
			IsActive:       profile.IsActive,
			DateOfBirth:    utils.FormatPtr(profile.DateOfBirth),
			AvatarURL:      profile.AvatarURL,
			CoverImageURL:  profile.CoverImageURL,
			Website:        profile.Website,
			Location:       profile.Location,
			Bio:            profile.Bio,
			LastSeenAt:     utils.FormatPtrOptional(profile.LastSeenAt),
			FollowersCount: profile.FollowersCount,
			FollowingCount: profile.FollowingCount,
			IsFollowing:    isFollowing,
			CreatedAt:      utils.Format(profile.CreatedAt),
			UpdatedAt:      utils.FormatPtr(profile.UpdatedAt),
		},
	}
}
