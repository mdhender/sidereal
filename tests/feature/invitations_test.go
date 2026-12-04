package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestAdminCanInviteNewUserAndInviteeCanAccept(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	emails := mailtest.New(client)

	client.ActingAs(&admin).
		Post("/admin/invitations", url.Values{
			"email": {"newgm@example.com"},
			"role":  {string(models.RoleGameMaster)},
		}).
		AssertRedirect("/admin/invitations")

	client.AssertDatabaseHas("invitations", db.Values{
		"email":      "newgm@example.com",
		"role":       models.RoleGameMaster,
		"invited_by": admin.ID,
	})

	var token string
	emails.AssertSent(func(m mails.UserInvitation, email *mail.Email) bool {
		if !email.HasTo("newgm@example.com") || m.Role != models.RoleGameMaster {
			return false
		}
		token = m.Token

		return token != ""
	})

	// Accept invitation as a guest (fresh unauthenticated client session).
	client.Post("/logout", nil)

	client.Get("/invitations/" + token).
		AssertOK().
		AssertInertia("Invitations/Accept")

	client.Post("/invitations/"+token, url.Values{
		"name":                  {"New GM"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"name":  "New GM",
		"email": "newgm@example.com",
		"role":  models.RoleGameMaster,
	})

	// Invitation cannot be reused.
	client.Post("/logout", nil)
	client.Get("/invitations/" + token).AssertStatus(410)
}

func TestExpiredInvitationCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	rawToken, tokenHash, err := models.GenerateInvitationToken()
	if err != nil {
		t.Fatal(err)
	}
	inv := models.Invitation{
		Email:     "expired@example.com",
		Role:      models.RolePlayer,
		TokenHash: tokenHash,
		InvitedBy: admin.ID,
		ExpiresAt: date.Now(client.Context()).Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &inv); err != nil {
		t.Fatal(err)
	}

	client.Get("/invitations/" + rawToken).AssertStatus(410)
}

func TestNonAdminCannotManageInvitations(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))

	client.ActingAs(&gm).Get("/admin/invitations").AssertForbidden()
	client.ActingAs(&gm).Post("/admin/invitations", url.Values{
		"email": {"someone@example.com"},
		"role":  {string(models.RolePlayer)},
	}).AssertForbidden()
}

func TestAdminCanRevokeInvitation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	inv := client.Create(factories.Invitation, func(i *models.Invitation) {
		i.InvitedBy = admin.ID
	})

	client.ActingAs(&admin).
		Delete(client.Route("admin.invitations.destroy", "invitation", &inv)).
		AssertRedirect("/admin/invitations")

	client.AssertModelMissing(&inv)
}
