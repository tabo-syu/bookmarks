// Package services は、起動時に 1 回だけ作り、アプリ全体で使い回すものをまとめる。
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/discord"
	"app/scrape"
)

type Services struct {
	Discord *discord.Client
	Scraper *scrape.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Discord: &discord.Client{
			Token:     env.String("DISCORD_TOKEN"),
			ChannelID: env.String("DISCORD_CHANNEL_ID"),
			BaseURL:   env.String("DISCORD_API_BASE", "https://discord.com/api/v10"),
		},
		Scraper: scrape.New(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
