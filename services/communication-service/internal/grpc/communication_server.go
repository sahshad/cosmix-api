package grpc

import (
	"context"

	"communication-service/internal/services"

	communicationpb "communication-service/internal/grpc/generated"
	grpcmapper "communication-service/internal/grpc/mapper"
	apperrors "cosmix/shared/core/errors"
	"cosmix/shared/core/utils"

	"github.com/google/uuid"
)

type CommunicationServer struct {
	communicationpb.UnimplementedCommunicationServiceServer

	conversationService *services.ConversationService
	messageService      *services.MessageService
}

func NewCommunicationServer(
	conversationService *services.ConversationService,
	messageService *services.MessageService,
) *CommunicationServer {
	return &CommunicationServer{
		conversationService: conversationService,
		messageService:      messageService,
	}
}

func (srv *CommunicationServer) CreateDirectConversation(ctx context.Context, req *communicationpb.CreateDirectConversationRequest) (*communicationpb.ConversationResponse, error) {
	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	participantID, err := parseUUID(req.ParticipantId, "participant_id")
	if err != nil {
		return nil, err
	}

	conversation, err := srv.conversationService.CreateDirect(ctx, userID, participantID)
	if err != nil {
		return nil, err
	}

	return &communicationpb.ConversationResponse{
		Conversation: grpcmapper.ConversationToProto(conversation),
	}, nil
}

func (srv *CommunicationServer) CreateGroupConversation(ctx context.Context, req *communicationpb.CreateGroupConversationRequest) (*communicationpb.ConversationResponse, error) {
	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	participantIDs, err := parseUUIDs(req.ParticipantIds, "participant_ids")
	if err != nil {
		return nil, err
	}

	conversation, err := srv.conversationService.CreateGroup(ctx, userID, req.Name, participantIDs, req.AvatarUrl)
	if err != nil {
		return nil, err
	}

	return &communicationpb.ConversationResponse{
		Conversation: grpcmapper.ConversationToProto(conversation),
	}, nil
}

func (srv *CommunicationServer) UpdateGroupConversation(ctx context.Context, req *communicationpb.UpdateGroupConversationRequest) (*communicationpb.ConversationResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	conversation, err := srv.conversationService.UpdateGroup(ctx, conversationID, userID, req.Name, req.AvatarUrl)
	if err != nil {
		return nil, err
	}

	return &communicationpb.ConversationResponse{
		Conversation: grpcmapper.ConversationToProto(conversation),
	}, nil
}

func (srv *CommunicationServer) AddGroupParticipants(ctx context.Context, req *communicationpb.AddGroupParticipantsRequest) (*communicationpb.ConversationResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	participantIDs, err := parseUUIDs(req.ParticipantIds, "participant_ids")
	if err != nil {
		return nil, err
	}

	conversation, err := srv.conversationService.AddParticipants(ctx, conversationID, userID, participantIDs)
	if err != nil {
		return nil, err
	}

	return &communicationpb.ConversationResponse{
		Conversation: grpcmapper.ConversationToProto(conversation),
	}, nil
}

func (srv *CommunicationServer) RemoveGroupParticipant(ctx context.Context, req *communicationpb.RemoveGroupParticipantRequest) (*communicationpb.RemoveGroupParticipantResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	participantID, err := parseUUID(req.ParticipantId, "participant_id")
	if err != nil {
		return nil, err
	}

	if err := srv.conversationService.RemoveParticipant(ctx, conversationID, userID, participantID); err != nil {
		return nil, err
	}

	return &communicationpb.RemoveGroupParticipantResponse{
		Success: true,
	}, nil
}

func (srv *CommunicationServer) GetConversations(ctx context.Context, req *communicationpb.GetConversationsRequest) (*communicationpb.ConversationListResponse, error) {
	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	params := grpcmapper.PaginationRequestFromProto(req.Page, req.Limit)

	result, err := srv.conversationService.List(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	return grpcmapper.ConversationListResponseToProto(result), nil
}

func (srv *CommunicationServer) GetConversation(ctx context.Context, req *communicationpb.GetConversationRequest) (*communicationpb.ConversationResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	conversation, err := srv.conversationService.Get(ctx, conversationID, userID)
	if err != nil {
		return nil, err
	}

	return &communicationpb.ConversationResponse{
		Conversation: grpcmapper.ConversationToProto(conversation),
	}, nil
}

func (srv *CommunicationServer) GetMessages(ctx context.Context, req *communicationpb.GetMessagesRequest) (*communicationpb.MessageListResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	params := grpcmapper.PaginationRequestFromProto(req.Page, req.Limit)

	result, err := srv.messageService.List(ctx, conversationID, userID, params)
	if err != nil {
		return nil, err
	}

	return grpcmapper.MessageListResponseToProto(result), nil
}

func (srv *CommunicationServer) SendMessage(ctx context.Context, req *communicationpb.SendMessageRequest) (*communicationpb.MessageResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	senderID, err := parseUUID(req.SenderId, "sender_id")
	if err != nil {
		return nil, err
	}

	message, err := srv.messageService.Send(ctx, conversationID, senderID, req.Content)
	if err != nil {
		return nil, err
	}

	return &communicationpb.MessageResponse{
		Message: grpcmapper.MessageToProto(message),
	}, nil
}

func (srv *CommunicationServer) MarkConversationRead(ctx context.Context, req *communicationpb.MarkConversationReadRequest) (*communicationpb.MarkConversationReadResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	if err := srv.conversationService.MarkRead(ctx, conversationID, userID); err != nil {
		return nil, err
	}

	return &communicationpb.MarkConversationReadResponse{
		Success: true,
	}, nil
}

func (srv *CommunicationServer) MarkMessageRead(ctx context.Context, req *communicationpb.MarkMessageReadRequest) (*communicationpb.MarkMessageReadResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	messageID, err := parseUUID(req.MessageId, "message_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	if err := srv.messageService.MarkMessageRead(ctx, conversationID, messageID, userID); err != nil {
		return nil, err
	}

	return &communicationpb.MarkMessageReadResponse{
		Success: true,
	}, nil
}

func (srv *CommunicationServer) GetMessageReadReceipts(ctx context.Context, req *communicationpb.GetMessageReadReceiptsRequest) (*communicationpb.MessageReadReceiptListResponse, error) {
	conversationID, err := parseUUID(req.ConversationId, "conversation_id")
	if err != nil {
		return nil, err
	}

	messageID, err := parseUUID(req.MessageId, "message_id")
	if err != nil {
		return nil, err
	}

	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	result, err := srv.messageService.GetReadReceipts(ctx, conversationID, messageID, userID)
	if err != nil {
		return nil, err
	}

	return grpcmapper.MessageReadReceiptListResponseToProto(result), nil
}

func (srv *CommunicationServer) GetUnreadCount(ctx context.Context, req *communicationpb.GetUnreadCountRequest) (*communicationpb.GetUnreadCountResponse, error) {
	userID, err := parseUUID(req.UserId, "user_id")
	if err != nil {
		return nil, err
	}

	count, err := srv.messageService.UnreadCount(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &communicationpb.GetUnreadCountResponse{
		Count: uint32(count),
	}, nil
}

func parseUUID(value string, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, apperrors.NewBadRequest(field, "invalid "+field)
	}

	return id, nil
}

func parseUUIDs(values []string, field string) ([]uuid.UUID, error) {
	ids, err := utils.ParseMany(values)
	if err != nil {
		return nil, apperrors.NewBadRequest(field, "invalid "+field)
	}

	return ids, nil
}
