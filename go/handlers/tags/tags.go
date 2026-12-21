package tags

import (
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	tags, err := model.Query[models.Tag]().Latest().Latest("id").
		WithWhere("bookmarks", func(q *model.Builder[models.Bookmark]) *model.Builder[models.Bookmark] {
			return q.Oldest("bookmarks.id")
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("tags.index", tags)
}

type showPage struct {
	Tag       models.Tag
	Bookmarks *pagination.Paginator[models.Bookmark]
}

func Show(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}
	bookmarks, err := models.ListBookmarks(r, model.Related[models.Bookmark](&tag))
	if err != nil {
		return web.Fail(err)
	}
	return web.View("tags.show", showPage{tag, bookmarks})
}
