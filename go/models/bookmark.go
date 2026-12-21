package models

import (
	"time"

	"go.laravel.com/model"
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
