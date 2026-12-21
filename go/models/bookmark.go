package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

type Bookmark struct {
	model.Model

	ID            int64
	URL           string
	Title         string
	Description   string
	UserID        int64
	CommentsCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time

	User     *User     `model:"belongs_to"`
	Tags     []Tag     `model:"belongs_to_many,table=bookmarks_tags"`
	Comments []Comment `model:"has_many"`
}

// ListBookmarks は、q に合うブックマークを新しい順に 12 件ずつ、一覧に要る関連と一緒に読む。
func ListBookmarks(r *web.Request, q *model.Builder[Bookmark]) (*pagination.Paginator[Bookmark], error) {
	return q.Latest().Latest("id").With("user").WithWhere("tags", oldestTagFirst).Paginate(r, r.Page(12))
}

// FindBookmark は、URL の {bookmark} が指すブックマークを、詳細画面に要る関連と一緒に読む。
func FindBookmark(r *web.Request) (Bookmark, error) {
	bookmark, err := model.FromRoute[Bookmark](r)
	if err != nil {
		return bookmark, err
	}
	return bookmark, loadDetails(r, &bookmark)
}

func loadDetails(ctx context.Context, bookmark *Bookmark) error {
	if err := model.Load(ctx, bookmark, "user"); err != nil {
		return err
	}
	if err := model.LoadWhere(ctx, bookmark, "tags", oldestTagFirst); err != nil {
		return err
	}
	return model.LoadWhere(ctx, bookmark, "comments", func(q *model.Builder[Comment]) *model.Builder[Comment] {
		return q.Oldest("id").With("user")
	})
}

func oldestTagFirst(q *model.Builder[Tag]) *model.Builder[Tag] { return q.Oldest("tags.id") }
