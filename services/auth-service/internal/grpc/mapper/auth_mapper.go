package grpcmapper

import (
	"auth-service/internal/dto"
	authpb "auth-service/internal/grpc/generated"
)

func RegisterRequestFromProto(req *authpb.RegisterRequest) *dto.RegisterDTO {
	return &dto.RegisterDTO{
		DisplayName: req.DisplayName,
		Email:       req.Email,
		Password:    req.Password,
	}
}

func VerifyEmailRequestFromProto(req *authpb.VerifyEmailRequest) *dto.VerifyEmailDTO {
	return &dto.VerifyEmailDTO{
		Token:    req.Token,
		Email:    req.Email,
		Password: req.Password,
	}
}

func LoginRequestFromProto(req *authpb.LoginRequest) *dto.LoginDTO {
	return &dto.LoginDTO{
		Email:    req.Email,
		Password: req.Password,
	}
}

func ResetPasswordRequestFromProto(req *authpb.ResetPasswordRequest) *dto.ResetPasswordDTO {
	return &dto.ResetPasswordDTO{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}
}

func AuthUserToProto(user *dto.AuthUserDTO) *authpb.AuthUser {
	if user == nil {
		return nil
	}

	return &authpb.AuthUser{
		Email:         user.Email,
		IsActive:      user.IsActive,
		EmailVerified: user.EmailVerified,
		LastLoginAt:   user.LastLoginAt,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}
}
