package dto

import (
	"cosmix/shared/core/pagination"

	"github.com/google/uuid"
)

type MediaItem struct {
	PublicID string
	URL      string
	Type     string
	Duration int
}

type Media struct {
	ID        uuid.UUID
	PostID    uuid.UUID
	PublicID  string
	URL       string
	Type      string
	Duration  *int
	CreatedAt string
	UpdatedAt string
}

type Like struct {
	ID        uuid.UUID
	PostID    uuid.UUID
	AuthorID  uuid.UUID
	CreatedAt string
	UpdatedAt string
}

type PostList struct {
	ID            uuid.UUID
	Content       string
	LikesCount    int
	CommentsCount int
	SharesCount   int
	IsLiked       bool
	IsOwner       bool
	CreatedAt     string
	UpdatedAt     string
	User          User
	Media         []Media
}

type PostListResponse struct {
	Posts      []PostList
	Pagination pagination.Response
}

type CreatePostRequest struct {
	Content string
	Media   []MediaItem
}

type UpdatePostRequest struct {
	Content string
	Media   []MediaItem
}
