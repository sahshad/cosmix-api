package mapper

import (
	"cosmix/shared/core/pagination"
	"cosmix/shared/core/utils"

	"communication-service/internal/dto"
	"communication-service/internal/models"

	"github.com/google/uuid"
)

func UserFromModel(user *models.CommunicationUser) dto.User {
	return dto.User{
		ID:          user.UserID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   utils.Deref(user.AvatarURL),
		IsVerified:  user.IsVerified,
	}
}

func ParticipantFromModel(participant *models.ConversationParticipant) dto.Participant {
	return dto.Participant{
		ID:          participant.UserID,
		Username:    participant.User.Username,
		DisplayName: participant.User.DisplayName,
		AvatarURL:   utils.Deref(participant.User.AvatarURL),
		IsVerified:  participant.User.IsVerified,
		Role:        participant.Role,
		JoinedAt:    utils.Format(participant.JoinedAt),
	}
}

func MessageFromModel(message *models.Message) *dto.Message {
	return &dto.Message{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		SenderID:       message.SenderID,
		Content:        message.Content,
		CreatedAt:      utils.Format(message.CreatedAt),
		UpdatedAt:      utils.FormatPtr(message.UpdatedAt),
		Sender:         UserFromModel(&message.Sender),
	}
}

func MessageReadReceiptFromModel(receipt *models.MessageReadReceipt) dto.MessageReadReceipt {
	return dto.MessageReadReceipt{
		User:   UserFromModel(&receipt.User),
		ReadAt: utils.Format(receipt.ReadAt),
	}
}

func ConversationFromModel(conversation *models.Conversation, unreadCount uint, userID uuid.UUID) *dto.Conversation {
	participants := make([]dto.Participant, 0, len(conversation.Participants))
	currentUserRole := ""

	for i := range conversation.Participants {
		participants = append(participants, ParticipantFromModel(&conversation.Participants[i]))
		if conversation.Participants[i].UserID == userID {
			currentUserRole = conversation.Participants[i].Role
		}
	}

	result := &dto.Conversation{
		ID:              conversation.ID,
		Type:            conversation.Type,
		Name:            utils.Deref(conversation.Name),
		AvatarURL:       utils.Deref(conversation.AvatarURL),
		CreatedBy:       conversation.CreatedBy,
		CreatedAt:       utils.Format(conversation.CreatedAt),
		UpdatedAt:       utils.FormatPtr(conversation.UpdatedAt),
		Participants:    participants,
		UnreadCount:     unreadCount,
		CurrentUserRole: currentUserRole,
	}

	if conversation.LastMessage != nil {
		result.LastMessage = MessageFromModel(conversation.LastMessage)
	}

	return result
}

func PaginationResponse(totalCount int64, params pagination.Request) pagination.Response {
	return pagination.Response{
		TotalCount: totalCount,
		Page:       params.Page,
		Limit:      params.Limit,
		TotalPages: pagination.TotalPages(totalCount, params.Limit),
	}
}
