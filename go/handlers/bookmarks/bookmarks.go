package bookmarks

import (
	"errors"
	"fmt"
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/scrape"
	"app/services"
)

const invalidURL = "無効なURL"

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

func Create(r *web.Request) *web.Response {
	tags, err := models.AllTags(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("bookmarks.create", tags)
}

type storeForm struct {
	URL    string  `json:"url"`
	TagIDs []int64 `json:"tag_ids"`
	Body   string  `json:"body"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required.Message(invalidURL)),
		rule.Field(&f.TagIDs, existingTags()),
	)
}

func existingTags() validation.Rule {
	return rule.Each(rule.Distinct, model.Exists[models.Tag]().Message("選んだタグは、もうありません。"))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}

	page, err := services.From(r).Scraper.Fetch(r, form.URL)
	if errors.Is(err, scrape.ErrNoTitle) {
		return web.Invalid("url", "ページのタイトルを取得できませんでした。")
	}
	if err != nil {
		slog.InfoContext(r, "ページを取得できない", "url", form.URL, "error", err)
		return web.Invalid("url", invalidURL)
	}

	bookmark := models.Bookmark{
		URL:         form.URL,
		Title:       page.Title,
		Description: page.Description,
		UserID:      models.CurrentUser(r).ID,
	}
	if err := models.CreateBookmark(r, &bookmark, form.TagIDs, form.Body); err != nil {
		return web.Fail(err)
	}

	message := "新しいブックマークが登録されました！\n" + bookmark.URL
	if form.Body != "" {
		message += "\nコメント : " + form.Body
	}
	services.From(r).Discord.Notify(r, message)

	return redirectTo(bookmark)
}

type editPage struct {
	Bookmark models.Bookmark
	TagIDs   []int64
	Tags     []models.Tag
}

func Edit(r *web.Request) *web.Response {
	bookmark, err := models.OwnBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &bookmark, "tags"); err != nil {
		return web.Fail(err)
	}
	tags, err := models.AllTags(r)
	if err != nil {
		return web.Fail(err)
	}

	page := editPage{Bookmark: bookmark, Tags: tags}
	for _, tag := range bookmark.Tags {
		page.TagIDs = append(page.TagIDs, tag.ID)
	}
	return web.View("bookmarks.edit", page)
}

type updateForm struct {
	URL    string  `json:"url"`
	TagIDs []int64 `json:"tag_ids"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required.Message(invalidURL)),
		rule.Field(&f.TagIDs, existingTags()),
	)
}

func Update(r *web.Request) *web.Response {
	bookmark, err := models.OwnBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !scrape.ValidURL(form.URL) {
		return web.Invalid("url", invalidURL)
	}
	if err := models.UpdateBookmark(r, &bookmark, form.URL, form.TagIDs); err != nil {
		return web.Fail(err)
	}
	return redirectTo(bookmark)
}

func Destroy(r *web.Request) *web.Response {
	bookmark, err := models.OwnBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := models.DeleteBookmark(r, &bookmark); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("home")
}

func redirectTo(bookmark models.Bookmark) *web.Response {
	return web.Redirect(fmt.Sprintf("/bookmarks/%d", bookmark.ID))
}
