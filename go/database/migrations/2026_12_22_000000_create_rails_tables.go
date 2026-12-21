package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createRailsTables は、Rails 版の最後のスキーマを作る。
//
// Rails 版から引き継いだ DB にはもうあるので、何もしない。空の DB から始めるときだけ使う。
// 列の型もインデックスの名前も Rails 版と同じにして、どちらの DB にも同じ変更を重ねられるようにする。
func createRailsTables(ctx context.Context) error {
	if exists, err := schema.HasTable(ctx, "users"); err != nil || exists {
		return err
	}

	for _, statement := range []string{
		`create table users (
			id bigserial primary key,
			encrypted_password varchar default '' not null,
			reset_password_token varchar,
			reset_password_sent_at timestamp(6),
			remember_created_at timestamp(6),
			created_at timestamp(6) not null,
			updated_at timestamp(6) not null,
			name varchar default '' not null
		)`,
		`create unique index index_users_on_name on users (name)`,
		`create unique index index_users_on_reset_password_token on users (reset_password_token)`,

		`create table bookmarks (
			id bigserial primary key,
			url text not null,
			title text not null,
			description text not null,
			created_at timestamp(6) not null,
			updated_at timestamp(6) not null,
			user_id bigint not null constraint fk_rails_c1ff6fa4ac references users,
			comments_count integer default 0 not null
		)`,
		`create index index_bookmarks_on_user_id on bookmarks (user_id)`,

		`create table tags (
			id bigserial primary key,
			name varchar not null,
			created_at timestamp(6) not null,
			updated_at timestamp(6) not null,
			user_id bigint not null constraint fk_rails_e689f6d0cc references users
		)`,
		`create index index_tags_on_user_id on tags (user_id)`,

		`create table bookmarks_tags (bookmark_id bigint, tag_id bigint)`,
		`create index index_bookmarks_tags_on_bookmark_id on bookmarks_tags (bookmark_id)`,
		`create index index_bookmarks_tags_on_tag_id on bookmarks_tags (tag_id)`,

		`create table comments (
			id bigserial primary key,
			body text not null,
			bookmark_id bigint not null constraint fk_rails_8983284a15 references bookmarks,
			created_at timestamp(6) not null,
			updated_at timestamp(6) not null,
			user_id bigint not null constraint fk_rails_03de2dc08c references users
		)`,
		`create index index_comments_on_bookmark_id on comments (bookmark_id)`,
		`create index index_comments_on_user_id on comments (user_id)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
