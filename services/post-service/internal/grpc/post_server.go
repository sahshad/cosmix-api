package grpc

import (
	"context"

	"cosmix/shared/core/utils"

	"post-service/internal/mapper"
	"post-service/internal/services"

	postpb "post-service/internal/grpc/generated"
	grpcmapper "post-service/internal/grpc/mapper"

	"github.com/google/uuid"
)

type PostServer struct {
	postpb.UnimplementedPostServiceServer

	postService        *services.PostService
	likeService        *services.LikeService
	commentService     *services.CommentService
	commentLikeService *services.CommentLikeService
}

func NewPostServer(
	postService *services.PostService,
	likeService *services.LikeService,
	commentService *services.CommentService,
	commentLikeService *services.CommentLikeService,
) *PostServer {
	return &PostServer{
		postService:        postService,
		likeService:        likeService,
		commentService:     commentService,
		commentLikeService: commentLikeService,
	}
}

func (srv *PostServer) CreatePost(ctx context.Context, req *postpb.CreatePostRequest) (*postpb.PostResponse, error) {
	input := grpcmapper.CreatePostRequestFromProto(req)

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	_, err = srv.postService.CreatePost(
		ctx,
		authorID,
		input,
	)
	if err != nil {
		return nil, err
	}

	return &postpb.PostResponse{
		Post: nil,
	}, nil
}

func (srv *PostServer) GetPost(ctx context.Context, req *postpb.GetPostRequest) (*postpb.PostResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	_, err = srv.postService.GetPostByID(
		ctx,
		postID,
	)
	if err != nil {
		return nil, err
	}

	return &postpb.PostResponse{
		Post: nil,
	}, nil
}

func (srv *PostServer) UpdatePost(ctx context.Context, req *postpb.UpdatePostRequest) (*postpb.PostResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	updateDTO := grpcmapper.UpdatePostRequestFromProto(req)

	_, err = srv.postService.UpdatePost(ctx, postID, userID, updateDTO)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func (srv *PostServer) DeletePost(ctx context.Context, req *postpb.DeletePostRequest) (*postpb.MessageResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	if err := srv.postService.DeletePost(ctx, postID, authorID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "post deleted",
	}, nil
}

func (srv *PostServer) LikePost(ctx context.Context, req *postpb.LikePostRequest) (*postpb.MessageResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	if err := srv.likeService.LikePost(ctx, postID, userID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "post liked",
	}, nil
}

func (srv *PostServer) UnlikePost(ctx context.Context, req *postpb.UnlikePostRequest) (*postpb.MessageResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	if err := srv.likeService.UnlikePost(ctx, postID, userID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "post unliked",
	}, nil
}

func (srv *PostServer) CreateComment(ctx context.Context, req *postpb.CreateCommentRequest) (*postpb.CommentResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	input, err := grpcmapper.CreateCommentRequestFromProto(req)
	if err != nil {
		return nil, err
	}

	comment, err := srv.commentService.CreateComment(
		ctx,
		postID,
		authorID,
		input,
	)
	if err != nil {
		return nil, err
	}

	return &postpb.CommentResponse{
		Comment: grpcmapper.CommentToProto(
			mapper.CommentFromModel(*comment, false, true),
		),
	}, nil
}

func (srv *PostServer) UpdateComment(ctx context.Context, req *postpb.UpdateCommentRequest) (*postpb.CommentResponse, error) {
	commentID, err := uuid.Parse(req.CommentId)
	if err != nil {
		return nil, err
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	comment, err := srv.commentService.UpdateComment(
		ctx,
		commentID,
		authorID,
		grpcmapper.UpdateCommentRequestFromProto(req),
	)
	if err != nil {
		return nil, err
	}

	return &postpb.CommentResponse{
		Comment: grpcmapper.CommentToProto(*comment),
	}, nil
}

func (srv *PostServer) DeleteComment(ctx context.Context, req *postpb.DeleteCommentRequest) (*postpb.MessageResponse, error) {
	commentID, err := uuid.Parse(req.CommentId)
	if err != nil {
		return nil, err
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, err
	}

	if err := srv.commentService.DeleteComment(ctx, commentID, authorID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "comment deleted",
	}, nil
}

func (srv *PostServer) LikeComment(ctx context.Context, req *postpb.LikeCommentRequest) (*postpb.MessageResponse, error) {
	commentID, err := uuid.Parse(req.CommentId)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	if err := srv.commentLikeService.LikeComment(ctx, commentID, userID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "comment liked",
	}, nil
}

func (srv *PostServer) UnlikeComment(ctx context.Context, req *postpb.UnlikeCommentRequest) (*postpb.MessageResponse, error) {
	commentID, err := uuid.Parse(req.CommentId)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	if err := srv.commentLikeService.UnlikeComment(ctx, commentID, userID); err != nil {
		return nil, err
	}

	return &postpb.MessageResponse{
		Message: "comment unliked",
	}, nil
}

func (srv *PostServer) GetComments(ctx context.Context, req *postpb.GetCommentsRequest) (*postpb.CommentListResponse, error) {
	postID, err := uuid.Parse(req.PostId)
	if err != nil {
		return nil, err
	}

	viewerID, err := utils.ParseOptional(req.UserId)
	if err != nil {
		return nil, err
	}

	result, err := srv.commentService.GetCommentsByPostID(
		ctx,
		postID,
		viewerID,
		grpcmapper.PaginationRequestFromProto(req.Page, req.Limit),
	)
	if err != nil {
		return nil, err
	}

	return grpcmapper.CommentListResponseToProto(result), nil
}

func (srv *PostServer) GetReplies(ctx context.Context, req *postpb.GetRepliesRequest) (*postpb.CommentListResponse, error) {
	commentID, err := uuid.Parse(req.CommentId)
	if err != nil {
		return nil, err
	}

	viewerID, err := utils.ParseOptional(req.UserId)
	if err != nil {
		return nil, err
	}

	result, err := srv.commentService.GetReplies(
		ctx,
		commentID,
		viewerID,
		grpcmapper.PaginationRequestFromProto(req.Page, req.Limit),
	)
	if err != nil {
		return nil, err
	}

	return grpcmapper.CommentListResponseToProto(result), nil
}

func (srv *PostServer) GetFeed(ctx context.Context, req *postpb.GetFeedRequest) (*postpb.PostListResponse, error) {
	viewerID, err := utils.ParseOptional(req.UserId)
	if err != nil {
		return nil, err
	}

	result, err := srv.postService.GetFeed(
		ctx,
		viewerID,
		grpcmapper.PaginationRequestFromProto(req.Page, req.Limit),
	)
	if err != nil {
		return nil, err
	}

	return grpcmapper.PostListResponseToProto(result), nil
}

func (srv *PostServer) GetUserPosts(ctx context.Context, req *postpb.GetUserPostsRequest) (*postpb.PostListResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	viewerID, err := utils.ParseOptional(req.ViewerId)
	if err != nil {
		return nil, err
	}

	result, err := srv.postService.GetUserPosts(
		ctx,
		userID,
		viewerID,
		grpcmapper.PaginationRequestFromProto(req.Page, req.Limit),
	)
	if err != nil {
		return nil, err
	}

	return grpcmapper.PostListResponseToProto(result), nil
}
