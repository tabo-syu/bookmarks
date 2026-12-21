package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Tag struct {
	model.Model

	ID        int64
	Name      string
	UserID    int64
	CreatedAt time.Time
	UpdatedAt time.Time

	Bookmarks []Bookmark `model:"belongs_to_many,table=bookmarks_tags"`
}

// AllTags は、ブックマークに付けられるタグを、作られた順に読む。
func AllTags(ctx context.Context) ([]Tag, error) {
	return model.Query[Tag]().Oldest("id").Get(ctx)
}

// OwnTag は、URL の {tag} が指すタグを、ログイン中の人のものに限って読む。
func OwnTag(r *web.Request) (Tag, error) {
	tag, err := model.FromRoute[Tag](r)
	if err == nil && tag.UserID != CurrentUser(r).ID {
		err = &db.NotFoundError{Table: "tags"}
	}
	return tag, err
}

// DeleteTag は、ブックマークとの紐付けごと消す。
func DeleteTag(ctx context.Context, tag *Tag) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from bookmarks_tags where tag_id = ?", tag.ID); err != nil {
			return err
		}
		return model.Delete(ctx, tag)
	})
}
