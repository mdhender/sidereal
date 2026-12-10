package gameusers

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type gameMemberView struct {
	ID     int64           `json:"id"`
	GameID int64           `json:"game_id"`
	UserID int64           `json:"user_id"`
	Role   models.GameRole `json:"role"`
	Name   string          `json:"name"`
	Email  string          `json:"email"`
}

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGame(&game)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.GameUser]().
		With("user").
		WhereEq("game_id", game.ID).
		OrderBy("role").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}

	availableUsers := []models.User{}
	if canManage {
		availableUsers, err = nonMemberUsers(r, members)
		if err != nil {
			return web.Fail(err)
		}
	}

	user := models.CurrentUser(r)
	memberViews, err := buildMemberViews(r, game.ID, members, canManage, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Members", inertia.Props{
		"game":           game,
		"members":        memberViews,
		"canManage":      canManage,
		"availableUsers": availableUsers,
	})
}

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

	return web.RedirectRoute("games.users.index", "game", &game)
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

	return web.RedirectRoute("games.users.index", "game", &game)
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

	return web.RedirectRoute("games.users.index", "game", &game)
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

func nonMemberUsers(r *web.Request, members []models.GameUser) ([]models.User, error) {
	query := model.Query[models.User]().OrderBy("name").OrderBy("id")
	if len(members) > 0 {
		ids := make([]int64, len(members))
		for i, m := range members {
			ids[i] = m.UserID
		}
		query = query.WhereNotIn("id", ids)
	}

	return query.Get(r)
}

func buildMemberViews(ctx context.Context, gameID int64, members []models.GameUser, canManage bool, viewerID int64) ([]gameMemberView, error) {
	speciesNameByUser := map[int64]string{}
	if !canManage {
		var err error
		speciesNameByUser, err = loadAssignedSpeciesNamesByUser(ctx, gameID)
		if err != nil {
			return nil, err
		}
	}

	views := make([]gameMemberView, 0, len(members))
	for _, m := range members {
		view := gameMemberView{
			ID:     m.ID,
			GameID: m.GameID,
			Role:   m.Role,
		}

		userName := "—"
		userEmail := "—"
		if m.User != nil {
			userName = m.User.Name
			userEmail = m.User.Email
		}

		switch {
		case canManage:
			view.UserID = m.UserID
			view.Name = userName
			view.Email = userEmail
		case m.Role == models.GameRoleMaster:
			view.Name = userName
			view.Email = userEmail
		case m.UserID == viewerID:
			if spName, ok := speciesNameByUser[m.UserID]; ok && spName != "" {
				view.Name = spName
			} else {
				view.Name = userName
			}
			view.Email = userEmail
		default:
			if spName, ok := speciesNameByUser[m.UserID]; ok && spName != "" {
				view.Name = spName
			} else {
				view.Name = "Unknown Species"
			}
			view.Email = "Unknown Email"
		}

		views = append(views, view)
	}

	return views, nil
}

func loadAssignedSpeciesNamesByUser(ctx context.Context, gameID int64) (map[int64]string, error) {
	assigned, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		WhereNotNull("user_id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load assigned species: %w", err)
	}
	if len(assigned) == 0 {
		return map[int64]string{}, nil
	}

	userBySpeciesID := make(map[int64]int64, len(assigned))
	for _, sp := range assigned {
		if sp.UserID != nil {
			userBySpeciesID[sp.ID] = *sp.UserID
		}
	}

	worldRows, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		OrderBy("turn_no").
		Get[models.WorldSpecies](ctx)
	if err != nil {
		return nil, fmt.Errorf("load world species names: %w", err)
	}

	names := make(map[int64]string, len(userBySpeciesID))
	for _, ws := range worldRows {
		if userID, ok := userBySpeciesID[ws.SpeciesID]; ok {
			names[userID] = ws.Name
		}
	}

	return names, nil
}
