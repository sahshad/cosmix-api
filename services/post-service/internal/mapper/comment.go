package mapper

import (
	"cosmix/shared/core/utils"

	"post-service/internal/dto"
	"post-service/internal/models"
)

func CommentFromModel(comment models.Comment, isLiked bool, isOwner bool) dto.Comment {
	return dto.Comment{
		ID:              comment.ID,
		PostID:          comment.PostID,
		AuthorID:        comment.UserID,
		ParentCommentID: comment.ParentCommentID,
		Content:         comment.Content,
		LikesCount:      comment.LikesCount,
		RepliesCount:    comment.RepliesCount,
		IsLiked:         isLiked,
		IsOwner:         isOwner,
		CreatedAt:       utils.Format(comment.CreatedAt),
		UpdatedAt:       utils.FormatPtr(comment.UpdatedAt),
		User:            UserFromModel(comment.User),
	}
}
