package services

import (
	"context"
	"fmt"

	"notification-service/internal/dto"
	"notification-service/internal/email"
	"notification-service/internal/models"
	"notification-service/internal/repositories"

	"cosmix/shared/core/pagination"
	authEvents "cosmix/shared/events/auth"

	"github.com/google/uuid"
)

type NotificationService struct {
	repo           *repositories.NotificationRepository
	mailDispatcher *email.MailDispatcher
}

func NewNotificationService(
	repo *repositories.NotificationRepository,
	mailDispatcher *email.MailDispatcher,
) *NotificationService {
	return &NotificationService{
		repo:           repo,
		mailDispatcher: mailDispatcher,
	}
}

func (svc *NotificationService) Create(ctx context.Context, notification *models.Notification) error {
	return svc.repo.Create(ctx, notification)
}

func (svc *NotificationService) GetUserNotifications(ctx context.Context, userID uuid.UUID, paginationRequest pagination.Request) (*dto.UserNotificationsResponse, error) {
	return svc.repo.GetUserNotifications(ctx, userID, paginationRequest)
}

func (svc *NotificationService) GetUnreadCount(userID uuid.UUID) (int64, error) {
	return svc.repo.GetUnreadCount(userID)
}

func (svc *NotificationService) MarkAsRead(notificationID uuid.UUID, userID uuid.UUID) error {
	return svc.repo.MarkAsRead(notificationID, userID)
}

func (svc *NotificationService) MarkAllAsRead(userID uuid.UUID) (int64, error) {
	return svc.repo.MarkAllAsRead(userID)
}

func (svc *NotificationService) HandleEmailVerification(ctx context.Context, event authEvents.AuthUserEmailVerification) error {
	verificationLink := fmt.Sprintf("http://localhost:3000/verify-email?token=%s", event.Token)
	templateData := map[string]any{
		"Title":            "Verify Your Email",
		"DisplayName":      event.DisplayName,
		"VerificationLink": verificationLink,
	}

	mailDto := email.SendEmailDTO{
		To:           event.Email,
		Subject:      "Verify your email",
		TemplateName: email.TemplateAuthVerification,
		TemplateData: templateData,
	}

	err := svc.mailDispatcher.Send(mailDto)
	if err != nil {
		return err
	}

	return nil
}

func (svc *NotificationService) HandleAuthUserForgotPasswordRequest(ctx context.Context, event authEvents.AuthUserForgotPasswordRequest) error {
	resetLink := fmt.Sprintf("http://localhost:3000/reset-password?token=%s", event.Token)
	templateData := map[string]any{
		"Title":          "Forgot Password",
		"DisplayName":    event.DisplayName,
		"ResetLink":      resetLink,
		"ExpiryDuration": "15 minutes",
	}

	mailDto := email.SendEmailDTO{
		To:           event.Email,
		Subject:      "Forgot Password",
		TemplateName: email.TemplateAuthForgotPassword,
		TemplateData: templateData,
	}

	err := svc.mailDispatcher.Send(mailDto)
	if err != nil {
		return err
	}

	return nil
}

func (svc *NotificationService) HandleAuthUserPasswordChanged(ctx context.Context, event authEvents.AuthUserPasswordChanged) error {
	templateData := map[string]any{
		"Title":       "Password Changed",
		"DisplayName": event.DisplayName,
	}

	mailDto := email.SendEmailDTO{
		To:           event.Email,
		Subject:      "Password Changed",
		TemplateName: email.TemplateAuthPasswordChanged,
		TemplateData: templateData,
	}

	err := svc.mailDispatcher.Send(mailDto)
	if err != nil {
		return err
	}

	return nil
}

// func (svc *NotificationService) SendEmailVerification(to string, token string) error {
// 	verificationLink := fmt.Sprintf("http://localhost:3000/verify-email?token=%s", token)
// 	err := svc.mailDispatcher.Send(
// 		email.SendEmailDTO{
// 			To:           to,
// 			Subject:      "Verify your email",
// 			TemplateName: email.TemplateAuthVerification,

// 			TemplateData: map[string]any{
// 				"Title": "Verify Your Email",

// 				"VerificationLink": verificationLink,
// 			},
// 		},
// 	)

// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
