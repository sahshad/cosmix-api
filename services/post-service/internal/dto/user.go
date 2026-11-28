package dto

import (
	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID
	Email       string
	Username    string
	DisplayName string
	AvatarURL   string
	CreatedAt   string
	UpdatedAt   string
}
