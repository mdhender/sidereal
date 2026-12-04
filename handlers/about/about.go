package about

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const RepositoryURL = "https://github.com/mdhender/sidereal"

func Show(r *web.Request) *web.Response {
	return inertia.Render("About", inertia.Props{
		"repositoryUrl": RepositoryURL,
	})
}
