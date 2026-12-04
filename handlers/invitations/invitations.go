package invitations

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const invitationTTL = 7 * 24 * time.Hour

type StoreInvitation struct {
	Email string      `json:"email" transform:"lowercase"`
	Role  models.Role `json:"role"`
}

func (StoreInvitation) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageInvitations())
}

func (f *StoreInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleGameMaster, models.RolePlayer)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		With("inviter").
		WhereNull("accepted_at").
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Invitations/Index", inertia.Props{
		"invitations": invitations,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	rawToken, tokenHash, err := models.GenerateInvitationToken()
	if err != nil {
		return web.Fail(err)
	}

	inviter := models.CurrentUser(r)
	invitation := models.Invitation{
		Email:     form.Email,
		Role:      form.Role,
		TokenHash: tokenHash,
		InvitedBy: inviter.ID,
		ExpiresAt: date.Now(r).Add(invitationTTL),
	}
	if err := model.Create(r, &invitation); err != nil {
		return web.Fail(err)
	}

	err = mail.To(mail.Addr(invitation.Email)).Send(r, mails.UserInvitation{
		Email:       invitation.Email,
		Role:        invitation.Role,
		InviterName: inviter.Name,
		Token:       rawToken,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation sent.")

	return web.RedirectRoute("admin.invitations.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.Invitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation revoked.")

	return web.RedirectRoute("admin.invitations.index")
}
