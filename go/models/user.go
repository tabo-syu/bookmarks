package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID            int64
	Name          string
	Password      string `db:"encrypted_password"`
	RememberToken *string
	CreatedAt     time.Time
	UpdatedAt     time.Time

	Tags []Tag `model:"has_many"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// Users は、名前でログインするユーザーを users テーブルから探す。
type Users struct {
	auth.ModelUsers[User]
}

func NewUsers() Users {
	return Users{auth.ModelUsers[User]{Username: "name"}}
}

// UpdatePassword は、Devise から引き継いだ encrypted_password 列に書く。
//
// 既定の実装は password 列に書こうとして失敗する。パスワードの変更だけでなく、
// Devise の $2a$ のハッシュを書き直すログインのときにも呼ばれる。
func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	return model.Update(ctx, user, db.Values{"encrypted_password": hash})
}

// CurrentUser は、ログイン中のユーザーを返す。ログインしていなければ nil。
func CurrentUser(ctx context.Context) *User { return auth.User[User](ctx) }
