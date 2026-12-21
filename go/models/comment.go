package models

import (
	"time"

	"go.laravel.com/model"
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
