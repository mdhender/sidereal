package gameusers

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreGameUser struct {
	UserID int64           `json:"user_id"`
	Role   models.GameRole `json:"role"`
}

func (f *StoreGameUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.GameRoleMaster, models.GameRolePlayer)),
	)
}

type UpdateGameUser struct {
	Role models.GameRole `json:"role"`
}

func (f *UpdateGameUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.GameRoleMaster, models.GameRolePlayer)),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGameUsers(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreGameUser]()
	if err != nil {
		return web.Fail(err)
	}

	membership := models.GameUser{
		GameID: game.ID,
		UserID: form.UserID,
		Role:   form.Role,
	}
	if err := model.Create(r, &membership); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("user_id", "That user is already in this game.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User added to game.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGameUsers(&game)); err != nil {
		return web.Fail(err)
	}

	targetUser, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	membership, err := model.Query[models.GameUser]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", targetUser.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateGameUser]()
	if err != nil {
		return web.Fail(err)
	}

	if membership.Role == models.GameRoleMaster && form.Role != models.GameRoleMaster {
		soleMaster, err := isSoleGameMaster(r, game.ID)
		if err != nil {
			return web.Fail(err)
		}
		if soleMaster {
			return web.Invalid("role", "A game must have at least one game master.")
		}
	}

	membership.Role = form.Role
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Member role updated.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGameUsers(&game)); err != nil {
		return web.Fail(err)
	}

	targetUser, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	membership, err := model.Query[models.GameUser]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", targetUser.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if membership.Role == models.GameRoleMaster {
		soleMaster, err := isSoleGameMaster(r, game.ID)
		if err != nil {
			return web.Fail(err)
		}
		if soleMaster {
			return web.Invalid("user_id", "Cannot remove the last game master from a game.")
		}
	}

	if err := model.Delete(r, &membership); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User removed from game.")

	return web.RedirectRoute("games.show", "game", &game)
}

func isSoleGameMaster(ctx context.Context, gameID int64) (bool, error) {
	count, err := model.Query[models.GameUser]().
		WhereEq("game_id", gameID).
		WhereEq("role", models.GameRoleMaster).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count <= 1, nil
}
