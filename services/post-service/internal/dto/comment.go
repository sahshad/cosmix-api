package dto

import (
	"cosmix/shared/core/pagination"

	"github.com/google/uuid"
)

type Comment struct {
	ID              uuid.UUID
	PostID          uuid.UUID
	AuthorID        uuid.UUID
	ParentCommentID *uuid.UUID
	Content         string
	LikesCount      int
	RepliesCount    int
	IsLiked         bool
	IsOwner         bool
	CreatedAt       string
	UpdatedAt       string
	User            User
}

type CommentListResponse struct {
	Comments   []Comment
	Pagination pagination.Response
}

type CreateCommentRequest struct {
	Content         string
	ParentCommentID *uuid.UUID
}

type UpdateCommentRequest struct {
	Content string
}
