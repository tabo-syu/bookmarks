// Package middleware は、アプリ独自のミドルウェアを置く。
package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// RequireLogin は、ログインしていない人をログイン画面に移し、理由を表示する。
type RequireLogin struct{}

func (RequireLogin) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) {
		r.Session().Flash("alert", "ログインもしくはアカウント登録してください。")
	}
	return auth.Authenticate{}.Handle(r, next)
}
