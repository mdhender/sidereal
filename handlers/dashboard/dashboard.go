package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	games, err := visibleGames(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"games": games,
	})
}

func visibleGames(r *web.Request, user *models.User) ([]models.Game, error) {
	if user.IsAdmin() {
		return model.Query[models.Game]().
			With("creator").
			Latest("created_at").
			OrderByDesc("id").
			Get(r)
	}

	memberships, err := model.Query[models.GameUser]().
		WhereEq("user_id", user.ID).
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
