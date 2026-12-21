// Package migrations は、DB のスキーマを変える手順を順番に並べる。
package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/session"
)

// All は、起動時に上から順に適用される。一度本番で適用したものは変えない。
var All = []db.Migration{
	{Name: "2026_12_22_000000_create_rails_tables", Run: createRailsTables},
	{Name: "2026_12_22_000001_create_sessions_table", Run: session.CreateTable},
	{Name: "2026_12_22_000002_add_remember_token_to_users", Run: addRememberTokenToUsers},
}
