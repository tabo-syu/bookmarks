// Package sessions は、ログインとログアウトを扱う。
package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response { return web.View("sessions.create", nil) }

type login struct {
	Name       string `json:"name"`
	Password   string `json:"password"`
	RememberMe bool   `json:"remember_me"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("ユーザー名を入力してください。")),
		rule.Field(&f.Password, rule.Required.Message("パスワードを入力してください。")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}

	// パスワードを確かめる前に数え、同時に大量に試されても制限が効くようにする
	attempts := "login:" + form.Name + "|" + r.IP()
	if _, err := rate.Attempt(r, attempts, rate.PerMinute(10)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("name", "ログインの失敗が続いています。:seconds 秒後にもう一度試してください。"))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Name, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("name", "ユーザー名またはパスワードが違います。")
	}
	if err := auth.Login(r, user, form.RememberMe); err != nil {
		return web.Fail(err)
	}
	if err := rate.Clear(r, attempts); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("home").With("notice", "ログインしました。")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("home").With("notice", "ログアウトしました。")
}
