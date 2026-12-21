package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/bookmarks"
	"app/handlers/home"
	"app/handlers/tags"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Index).Name("home")

	route.Get("/bookmarks", bookmarks.Index)
	route.Get("/bookmarks/{bookmark}", bookmarks.Show)

	route.Get("/tags", tags.Index)
	route.Get("/tags/{tag}", tags.Show)

	route.Get("/users/{user}", users.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
