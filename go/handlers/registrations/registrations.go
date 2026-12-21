// Package registrations は、ユーザー登録を扱う。
package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response { return web.View("registrations.create", nil) }

type signUp struct {
	Name                 string `json:"name"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *signUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("ユーザー名を入力してください。"),
			rule.Max(255).Message("ユーザー名は :max 文字以内で入力してください。"),
			model.Unique[models.User]().Message("このユーザー名はすでに使われています。"),
		),
		rule.Field(&f.Password,
			rule.Required.Message("パスワードを入力してください。"),
			hash.Password.Message("パスワードが長すぎます。"),
			rule.Confirmed.Message("確認用のパスワードが一致しません。"),
		),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[signUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("home").With("notice", "アカウント登録が完了しました。")
}
