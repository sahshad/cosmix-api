package mapper

import (
	"cosmix/shared/core/utils"

	"post-service/internal/dto"
	"post-service/internal/models"
)

func PostListFromModel(post models.Post, isLiked bool, isOwner bool) dto.PostList {
	mediaList := utils.Map(post.Media, MediaFromModel)

	return dto.PostList{
		ID:            post.ID,
		Content:       post.Content,
		LikesCount:    post.LikesCount,
		CommentsCount: post.CommentsCount,
		IsLiked:       isLiked,
		IsOwner:       isOwner,
		CreatedAt:     utils.Format(post.CreatedAt),
		UpdatedAt:     utils.FormatPtr(post.UpdatedAt),
		User:          UserFromModel(post.User),
		Media:         mediaList,
	}
}

func MediaFromModel(media models.PostMedia) dto.Media {
	return dto.Media{
		ID:        media.ID,
		PostID:    media.PostID,
		PublicID:  media.PublicID,
		URL:       media.URL,
		Type:      media.Type,
		Duration:  media.Duration,
		CreatedAt: utils.Format(media.CreatedAt),
	}
}
