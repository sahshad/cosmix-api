package grpcmapper

import (
	"cosmix/shared/core/utils"

	"post-service/internal/dto"

	postpb "post-service/internal/grpc/generated"
)

func CreateCommentRequestFromProto(req *postpb.CreateCommentRequest) (*dto.CreateCommentRequest, error) {
	parentCommentID, err := utils.ParseOptionalPtr(req.ParentCommentId)
	if err != nil {
		return nil, err
	}

	return &dto.CreateCommentRequest{
		Content:         req.Content,
		ParentCommentID: parentCommentID,
	}, nil
}

func UpdateCommentRequestFromProto(req *postpb.UpdateCommentRequest) *dto.UpdateCommentRequest {
	return &dto.UpdateCommentRequest{
		Content: req.Content,
	}
}

func CommentListResponseToProto(result *dto.CommentListResponse) *postpb.CommentListResponse {
	response := &postpb.CommentListResponse{
		Pagination: PaginationToProto(result.Pagination),
	}

	for _, comment := range result.Comments {
		response.Comments = append(
			response.Comments,
			CommentToProto(comment),
		)
	}

	return response
}

func CommentToProto(comment dto.Comment) *postpb.Comment {
	return &postpb.Comment{
		Id:              utils.String(comment.ID),
		PostId:          utils.String(comment.PostID),
		AuthorId:        utils.String(comment.AuthorID),
		Content:         comment.Content,
		LikesCount:      int32(comment.LikesCount),
		RepliesCount:    int32(comment.RepliesCount),
		IsLiked:         comment.IsLiked,
		IsOwner:         comment.IsOwner,
		ParentCommentId: utils.StringPtr(comment.ParentCommentID),
		CreatedAt:       comment.CreatedAt,
		UpdatedAt:       comment.UpdatedAt,
		User:            UserToProto(comment.User),
	}
}
