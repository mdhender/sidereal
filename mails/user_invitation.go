package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

type UserInvitation struct {
	Email       string
	Role        models.Role
	InviterName string
	Token       string
}

func (m UserInvitation) Build(context.Context) mail.Message {
	return mail.Message{
		Subject: "You've been invited to join",
		View:    "mails.user-invitation",
		Data:    m,
	}
}
