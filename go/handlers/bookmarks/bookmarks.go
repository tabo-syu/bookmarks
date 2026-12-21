package bookmarks

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	bookmarks, err := models.ListBookmarks(r, model.Query[models.Bookmark]())
	if err != nil {
		return web.Fail(err)
	}
	return web.View("bookmarks.index", bookmarks)
}

func Show(r *web.Request) *web.Response {
	bookmark, err := models.FindBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("bookmarks.show", bookmark)
}
