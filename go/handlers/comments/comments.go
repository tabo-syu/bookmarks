// Package comments は、ブックマークへのコメントを扱う。
package comments

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type storeForm struct {
	Body string `json:"body"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required.Message("コメントを入力してください。")),
	)
}

func Store(r *web.Request) *web.Response {
	bookmark, err := model.FromRoute[models.Bookmark](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	comment := models.Comment{Body: form.Body, BookmarkID: bookmark.ID, UserID: user.ID}
	if err := models.CreateComment(r, &comment); err != nil {
		return web.Fail(err)
	}
	services.From(r).Discord.Notify(r, fmt.Sprintf(
		"**新しいコメントが投稿されました！**\n\n> %s: %s\n\n%s", user.Name, comment.Body, bookmark.URL))

	return redirectTo(bookmark.ID)
}

func Destroy(r *web.Request) *web.Response {
	comment, err := models.OwnComment(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := models.DeleteComment(r, &comment); err != nil {
		return web.Fail(err)
	}
	return redirectTo(comment.BookmarkID)
}

func redirectTo(bookmarkID int64) *web.Response {
	return web.Redirect(fmt.Sprintf("/bookmarks/%d", bookmarkID))
}
