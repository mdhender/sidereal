package games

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

	"app/actions"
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

type StoreGame struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (StoreGame) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.CreateGame())
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

type UpdateGame struct {
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Status      models.GameStatus `json:"status"`
}

func (f *UpdateGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.GameActive, models.GameArchived)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var (
		games []models.Game
		err   error
	)
	if user.IsAdmin() {
		games, err = model.Query[models.Game]().
			With("creator").
			Latest("created_at").
			OrderByDesc("id").
			Get(r)
	} else {
		games, err = memberGames(r, user.ID)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Index", inertia.Props{
		"games": games,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateGame()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	creator := models.CurrentUser(r)
	game, err := db.TransactionValue(r, func(ctx context.Context) (models.Game, error) {
		game := models.Game{
			Name:        form.Name,
			Description: form.Description,
			Status:      models.GameActive,
			CreatedBy:   creator.ID,
		}
		if err := model.Create(ctx, &game); err != nil {
			return models.Game{}, err
		}

		membership := models.GameUser{
			GameID: game.ID,
			UserID: creator.ID,
			Role:   models.GameRoleMaster,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return models.Game{}, err
		}

		return game, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game created.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Show(r *web.Request) *web.Response {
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

	galaxySummary, _, err := actions.LoadGalaxyState(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	turnSummary, err := actions.LoadTurnSummary(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	playerSpecies, err := actions.FindPlayerSpecies(r, game.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	memberViews, err := buildMemberViews(r, game.ID, members, canManage, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Show", inertia.Props{
		"game":           game,
		"members":        memberViews,
		"canManage":      canManage,
		"availableUsers": availableUsers,
		"galaxySummary":  galaxySummary,
		"turnSummary":    turnSummary,
		"playerSpecies":  playerSpecies,
	})
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Edit", inertia.Props{
		"game": game,
	})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateGame]()
	if err != nil {
		return web.Fail(err)
	}

	game.Name = form.Name
	game.Description = form.Description
	game.Status = form.Status
	if err := model.Save(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game updated.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game deleted.")

	return web.RedirectRoute("games.index")
}

func memberGames(r *web.Request, userID int64) ([]models.Game, error) {
	memberships, err := model.Query[models.GameUser]().
		WhereEq("user_id", userID).
		Get(r)
	if err != nil {
		return nil, err
	}
	if len(memberships) == 0 {
		return []models.Game{}, nil
	}

	ids := make([]int64, len(memberships))
	for i, m := range memberships {
		ids[i] = m.GameID
	}

	return model.Query[models.Game]().
		With("creator").
		WhereIn("id", ids).
		Latest("created_at").
		OrderByDesc("id").
		Get(r)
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
