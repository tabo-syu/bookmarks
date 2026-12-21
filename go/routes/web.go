package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/bookmarks"
	"app/handlers/home"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tags"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Index).Name("home")

	route.Get("/bookmarks", bookmarks.Index)
	route.Get("/bookmarks/{bookmark}", bookmarks.Show)

	route.Get("/tags", tags.Index)
	route.Get("/tags/{tag}", tags.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/users/sign_up", registrations.Create)
		route.Post("/users", registrations.Store)
		route.Get("/users/sign_in", sessions.Create).Name("login")
		route.Post("/users/sign_in", sessions.Store)
	})
	route.Delete("/users/sign_out", sessions.Destroy)

	route.Get("/users/{user}", users.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
