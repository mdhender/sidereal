package invitationacceptances

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AcceptInvitation struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *AcceptInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	invitation, err := findPendingInvitation(r, token)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Invitations/Accept", inertia.Props{
		"token": token,
		"email": invitation.Email,
		"role":  invitation.Role,
	})
}

func Store(r *web.Request) *web.Response {
	token := r.PathValue("token")
	invitation, err := findPendingInvitation(r, token)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AcceptInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user, err := db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		user := models.User{
			Name:            form.Name,
			Email:           invitation.Email,
			Role:            invitation.Role,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		invitation.AcceptedAt = &now
		if err := model.Save(ctx, &invitation); err != nil {
			return models.User{}, err
		}

		return user, nil
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "An account with this email address already exists.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func findPendingInvitation(r *web.Request, rawToken string) (models.Invitation, error) {
	invitation, err := model.Query[models.Invitation]().
		WhereEq("token_hash", models.HashInvitationToken(rawToken)).
		First(r)
	if db.IsNotFound(err) {
		return models.Invitation{}, web.Errorf(http.StatusNotFound, "This invitation link is invalid.")
	}
	if err != nil {
		return models.Invitation{}, err
	}

	if !invitation.IsPending(date.Now(r)) {
		return models.Invitation{}, web.Errorf(http.StatusGone, "This invitation has expired or has already been used.")
	}

	return invitation, nil
}
