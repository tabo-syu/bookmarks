// Package bootstrap は、アプリ全体の組み立てをまとめる。
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/models"
	"app/resources"
	"app/routes"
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
		ViewFuncs: views.Funcs,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
	}
}
