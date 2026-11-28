package grpcmapper

import (
	"user-service/internal/dto"
	userpb "user-service/internal/grpc/generated"
)

func UpdateProfileRequestFromProto(req *userpb.UpdateProfileRequest) *dto.UpdateProfileDTO {
	return &dto.UpdateProfileDTO{
		DisplayName:   req.DisplayName,
		Username:      req.Username,
		DateOfBirth:   req.DateOfBirth,
		AvatarURL:     req.AvatarUrl,
		CoverImageURL: req.CoverImageUrl,
		Website:       req.Website,
		Location:      req.Location,
		Bio:           req.Bio,
	}
}

func UserToProto(user dto.UserResponse) *userpb.User {
	return &userpb.User{
		Id:             user.UserID.String(),
		DisplayName:    user.DisplayName,
		Username:       user.Username,
		Email:          user.Email,
		IsPrivate:      user.IsPrivate,
		IsVerified:     user.IsVerified,
		IsActive:       user.IsActive,
		DateOfBirth:    user.DateOfBirth,
		AvatarUrl:      user.AvatarURL,
		CoverImageUrl:  user.CoverImageURL,
		Website:        user.Website,
		Location:       user.Location,
		Bio:            user.Bio,
		LastSeenAt:     user.LastSeenAt,
		FollowersCount: int32(user.FollowersCount),
		FollowingCount: int32(user.FollowingCount),
		IsFollowing:    user.IsFollowing,
		CreatedAt:      user.CreatedAt,
		UpdatedAt:      user.UpdatedAt,
	}
}

func UserProfileResponseToProto(profile dto.UserProfileResponse) *userpb.UserProfileResponse {
	return &userpb.UserProfileResponse{
		User: UserToProto(profile.User),
	}
}

func UserListResponseToProto(users []dto.UserResponse) *userpb.UserListResponse {
	response := &userpb.UserListResponse{
		Users: make([]*userpb.User, 0, len(users)),
	}
	for _, user := range users {
		response.Users = append(response.Users, UserToProto(user))
	}
	return response
}
