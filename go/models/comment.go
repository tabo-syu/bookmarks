package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Comment struct {
	model.Model

	ID         int64
	Body       string
	BookmarkID int64
	UserID     int64
	CreatedAt  time.Time
	UpdatedAt  time.Time

	User *User `model:"belongs_to"`
}

// CreateComment は、コメントを保存し、ブックマークのコメント件数を増やす。
func CreateComment(ctx context.Context, comment *Comment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, comment); err != nil {
			return err
		}
		return addCommentsCount(ctx, comment.BookmarkID, 1)
	})
}

// OwnComment は、URL の {bookmark} に付いた {comment} を、ログイン中の人のものに限って読む。
func OwnComment(r *web.Request) (Comment, error) {
	bookmark, err := model.FromRoute[Bookmark](r)
	if err != nil {
		return Comment{}, err
	}
	comment, err := model.FromRoute[Comment](r)
	if err == nil && (comment.BookmarkID != bookmark.ID || comment.UserID != CurrentUser(r).ID) {
		err = &db.NotFoundError{Table: "comments"}
	}
	return comment, err
}

// DeleteComment は、コメントを消し、ブックマークのコメント件数を減らす。
func DeleteComment(ctx context.Context, comment *Comment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		result, err := db.Exec(ctx, "delete from comments where id = ?", comment.ID)
		if err != nil {
			return err
		}
		// 二重に送信されても、件数は実際に消えた分だけ減らす
		deleted, err := result.RowsAffected()
		if err != nil {
			return err
		}
		return addCommentsCount(ctx, comment.BookmarkID, -deleted)
	})
}

func addCommentsCount(ctx context.Context, bookmarkID, n int64) error {
	_, err := db.Exec(ctx, "update bookmarks set comments_count = comments_count + ? where id = ?", n, bookmarkID)
	return err
}
