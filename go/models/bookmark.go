package models

import (
	"context"
	"time"

	"go.laravel.com/db"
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

// OwnBookmark は、URL の {bookmark} が指すブックマークを、ログイン中の人のものに限って読む。
func OwnBookmark(r *web.Request) (Bookmark, error) {
	bookmark, err := model.FromRoute[Bookmark](r)
	if err == nil && bookmark.UserID != CurrentUser(r).ID {
		err = &db.NotFoundError{Table: "bookmarks"}
	}
	return bookmark, err
}

// CreateBookmark は、ブックマークをタグと一緒に保存する。comment が空でなければ、投稿者のコメントも付ける。
func CreateBookmark(ctx context.Context, bookmark *Bookmark, tagIDs []int64, comment string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, bookmark); err != nil {
			return err
		}
		if _, err := model.Sync(ctx, bookmark, "tags", tagIDs); err != nil {
			return err
		}
		if comment == "" {
			return nil
		}
		return CreateComment(ctx, &Comment{Body: comment, BookmarkID: bookmark.ID, UserID: bookmark.UserID})
	})
}

// UpdateBookmark は、URL とタグを変える。タイトルと説明は取得し直さない。
func UpdateBookmark(ctx context.Context, bookmark *Bookmark, url string, tagIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, bookmark, db.Values{"url": url}); err != nil {
			return err
		}
		_, err := model.Sync(ctx, bookmark, "tags", tagIDs)
		return err
	})
}

// DeleteBookmark は、付いているコメントとタグの紐付けごと消す。
func DeleteBookmark(ctx context.Context, bookmark *Bookmark) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from comments where bookmark_id = ?", bookmark.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from bookmarks_tags where bookmark_id = ?", bookmark.ID); err != nil {
			return err
		}
		return model.Delete(ctx, bookmark)
	})
}
