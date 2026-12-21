// Package bootstrap は、アプリ全体の組み立てをまとめる。
package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/views"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// 本番では cloudflared だけがアプリに接続でき、TLS もそこより外で終わる
			m.Proxies = []string{"*"}
			m.Web.Append(auth.Session[models.User]{Username: "name"})
		},
		Users:     []laravel.UserProvider{laravel.Users[models.User](models.NewUsers())},
		Views:     resources.Views,
		ViewFuncs: viewFuncs,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,

		Services: laravel.BuildServices(services.New),
	}
}

func viewFuncs(ctx context.Context) template.FuncMap {
	funcs := views.Funcs()
	// owns は、userID がログイン中の人かどうかを返す
	funcs["owns"] = func(userID int64) bool {
		user := models.CurrentUser(ctx)
		return user != nil && user.ID == userID
	}
	return funcs
}
