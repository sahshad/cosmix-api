package grpcmapper

import (
	"cosmix/shared/core/pagination"
	"cosmix/shared/core/utils"

	"post-service/internal/dto"

	postpb "post-service/internal/grpc/generated"
)

func CreatePostRequestFromProto(req *postpb.CreatePostRequest) *dto.CreatePostRequest {
	return &dto.CreatePostRequest{
		Content: req.Content,
		Media:   mediaItemsFromProto(req.Media),
	}
}

func UpdatePostRequestFromProto(req *postpb.UpdatePostRequest) *dto.UpdatePostRequest {
	return &dto.UpdatePostRequest{
		Content: req.Content,
		Media:   mediaItemsFromProto(req.Media),
	}
}

func mediaItemsFromProto(mediaItems []*postpb.MediaItem) []dto.MediaItem {
	var result []dto.MediaItem

	for _, media := range mediaItems {
		result = append(result, dto.MediaItem{
			PublicID: media.PublicId,
			URL:      media.Url,
			Type:     media.Type,
			Duration: int(media.Duration),
		})
	}

	return result
}

func PaginationRequestFromProto(page, limit int32) *pagination.Request {
	return &pagination.Request{
		Page:  int64(page),
		Limit: int64(limit),
	}
}

func PostListResponseToProto(result *dto.PostListResponse) *postpb.PostListResponse {
	response := &postpb.PostListResponse{
		Pagination: PaginationToProto(result.Pagination),
	}

	for _, post := range result.Posts {
		response.Posts = append(
			response.Posts,
			PostToProto(post),
		)
	}

	return response
}

func PostToProto(post dto.PostList) *postpb.Post {
	result := &postpb.Post{
		Id:            utils.String(post.ID),
		Content:       post.Content,
		LikesCount:    int32(post.LikesCount),
		CommentsCount: int32(post.CommentsCount),
		SharesCount:   int32(post.SharesCount),
		IsLiked:       post.IsLiked,
		IsOwner:       post.IsOwner,
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
		User:          UserToProto(post.User),
	}

	for _, media := range post.Media {
		result.Media = append(
			result.Media,
			MediaToProto(media),
		)
	}

	return result
}

func MediaToProto(media dto.Media) *postpb.Media {
	result := &postpb.Media{
		Id:        utils.String(media.ID),
		PostId:    utils.String(media.PostID),
		PublicId:  media.PublicID,
		Url:       media.URL,
		Type:      media.Type,
		CreatedAt: media.CreatedAt,
		UpdatedAt: media.UpdatedAt,
	}

	if media.Duration != nil {
		result.Duration = int32(*media.Duration)
	}

	return result
}

func UserToProto(user dto.User) *postpb.User {
	return &postpb.User{
		Id:          utils.String(user.ID),
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarURL,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

func PaginationToProto(p pagination.Response) *postpb.Pagination {
	return &postpb.Pagination{
		TotalCount: int32(p.TotalCount),
		Page:       int32(p.Page),
		Limit:      int32(p.Limit),
		TotalPages: int32(p.TotalPages),
	}
}
