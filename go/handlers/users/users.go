package users

import (
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

type showPage struct {
	User      models.User
	Bookmarks *pagination.Paginator[models.Bookmark]
	Tags      []models.Tag
}

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	bookmarks, err := models.ListBookmarks(r, model.Query[models.Bookmark]().WhereEq("user_id", user.ID))
	if err != nil {
		return web.Fail(err)
	}
	tags, err := model.Query[models.Tag]().WhereEq("user_id", user.ID).Oldest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("users.show", showPage{user, bookmarks, tags})
}
