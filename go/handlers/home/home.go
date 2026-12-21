package home

import (
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/contributions"
	"app/models"
)

type page struct {
	Bookmarks     *pagination.Paginator[models.Bookmark]
	Tags          []models.Tag
	Contributions [][]contributions.Day
}

func Index(r *web.Request) *web.Response {
	bookmarks, err := models.ListBookmarks(r, model.Query[models.Bookmark]())
	if err != nil {
		return web.Fail(err)
	}
	tags, err := model.Query[models.Tag]().Latest().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	graph, err := contributions.Recent(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("home.index", page{bookmarks, tags, graph})
}
