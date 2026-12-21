package models

import (
	"time"

	"go.laravel.com/model"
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
