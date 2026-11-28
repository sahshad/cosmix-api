package grpcmapper

import (
	"communication-service/internal/dto"
	communicationpb "communication-service/internal/grpc/generated"
	"cosmix/shared/core/pagination"
)

func PaginationRequestFromProto(page, limit uint32) pagination.Request {
	page, limit = pagination.Normalize(page, limit, 20, 100)
	return pagination.Request{
		Page:  int64(page),
		Limit: int64(limit),
	}
}

func PaginationToProto(p pagination.Response) *communicationpb.Pagination {
	return &communicationpb.Pagination{
		TotalCount: uint32(p.TotalCount),
		Page:       uint32(p.Page),
		Limit:      uint32(p.Limit),
		TotalPages: uint32(p.TotalPages),
	}
}

func UserToProto(user *dto.User) *communicationpb.User {
	return &communicationpb.User{
		Id:          user.ID.String(),
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarURL,
		IsVerified:  user.IsVerified,
	}
}

func ParticipantToProto(participant *dto.Participant) *communicationpb.ConversationParticipant {
	return &communicationpb.ConversationParticipant{
		Id:          participant.ID.String(),
		Username:    participant.Username,
		DisplayName: participant.DisplayName,
		AvatarUrl:   participant.AvatarURL,
		IsVerified:  participant.IsVerified,
		Role:        participant.Role,
		JoinedAt:    participant.JoinedAt,
	}
}

func MessageToProto(message *dto.Message) *communicationpb.Message {
	return &communicationpb.Message{
		Id:             message.ID.String(),
		ConversationId: message.ConversationID.String(),
		SenderId:       message.SenderID.String(),
		Content:        message.Content,
		CreatedAt:      message.CreatedAt,
		UpdatedAt:      message.UpdatedAt,
		Sender:         UserToProto(&message.Sender),
		ReadCount:      uint32(message.ReadCount),
	}
}

func MessageReadReceiptToProto(receipt *dto.MessageReadReceipt) *communicationpb.MessageReadReceipt {
	return &communicationpb.MessageReadReceipt{
		User:   UserToProto(&receipt.User),
		ReadAt: receipt.ReadAt,
	}
}

func MessageReadReceiptListResponseToProto(result *dto.MessageReadReceiptListResponse) *communicationpb.MessageReadReceiptListResponse {
	receipts := make([]*communicationpb.MessageReadReceipt, 0, len(result.Receipts))
	for i := range result.Receipts {
		receipts = append(receipts, MessageReadReceiptToProto(&result.Receipts[i]))
	}
	return &communicationpb.MessageReadReceiptListResponse{
		Receipts: receipts,
	}
}

func ConversationToProto(conversation *dto.Conversation) *communicationpb.Conversation {
	participants := make([]*communicationpb.ConversationParticipant, 0, len(conversation.Participants))
	for i := range conversation.Participants {
		participants = append(participants, ParticipantToProto(&conversation.Participants[i]))
	}

	result := &communicationpb.Conversation{
		Id:              conversation.ID.String(),
		Type:            conversation.Type,
		Name:            conversation.Name,
		AvatarUrl:       conversation.AvatarURL,
		CreatedBy:       conversation.CreatedBy.String(),
		CreatedAt:       conversation.CreatedAt,
		UpdatedAt:       conversation.UpdatedAt,
		Participants:    participants,
		UnreadCount:     uint32(conversation.UnreadCount),
		CurrentUserRole: conversation.CurrentUserRole,
	}

	if conversation.LastMessage != nil {
		result.LastMessage = MessageToProto(conversation.LastMessage)
	}

	return result
}

func ConversationListResponseToProto(result *dto.ConversationListResponse) *communicationpb.ConversationListResponse {
	conversations := make([]*communicationpb.Conversation, 0, len(result.Conversations))
	for i := range result.Conversations {
		conversations = append(conversations, ConversationToProto(&result.Conversations[i]))
	}
	return &communicationpb.ConversationListResponse{
		Conversations: conversations,
		Pagination:    PaginationToProto(result.Pagination),
	}
}

func MessageListResponseToProto(result *dto.MessageListResponse) *communicationpb.MessageListResponse {
	messages := make([]*communicationpb.Message, 0, len(result.Messages))
	for i := range result.Messages {
		messages = append(messages, MessageToProto(&result.Messages[i]))
	}
	return &communicationpb.MessageListResponse{
		Messages:   messages,
		Pagination: PaginationToProto(result.Pagination),
	}
}
