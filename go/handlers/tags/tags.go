package tags

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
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

func Create(r *web.Request) *web.Response { return web.View("tags.create", nil) }

type tagForm struct {
	Name string `json:"name"`
}

func (f *tagForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("名前を入力してください。")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[tagForm]()
	if err != nil {
		return web.Fail(err)
	}
	tag := models.Tag{Name: form.Name, UserID: models.CurrentUser(r).ID}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(err)
	}
	return redirectTo(tag)
}

func Edit(r *web.Request) *web.Response {
	tag, err := models.OwnTag(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("tags.edit", tag)
}

func Update(r *web.Request) *web.Response {
	tag, err := models.OwnTag(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[tagForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &tag, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	return redirectTo(tag)
}

func Destroy(r *web.Request) *web.Response {
	tag, err := models.OwnTag(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := models.DeleteTag(r, &tag); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("home")
}

func redirectTo(tag models.Tag) *web.Response {
	return web.Redirect(fmt.Sprintf("/tags/%d", tag.ID))
}
