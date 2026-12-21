# Bookmarks（Laravel Go 版）

Rails 版からの移行先。公式の [Laravel Go](https://laravel.com/go/docs)（`go.laravel.com`）で作る。2026-12-22 から本番で動いている。[`ruby/`](../ruby/) にある Rails 版は、戻すときのために残している。戻し方は [CUTOVER.md](CUTOVER.md) を参照。

```bash
cp .env.example .env            # APP_KEY は go run . key:generate --show で作る
go run . migrate                # DB のスキーマを作る、または更新する
go run .                        # http://localhost:8000
go test ./...                   # 単体テスト
e2e/run.sh go                   # E2E テスト（e2e/README.md を参照）
```

## 決めごと

- **フレームワークは v0.4.0 に固定する。** 1.0 より前は破壊的変更がありうるので、上げるときは同梱の `docs/upgrade.md` を読む。API は推測せず、同梱のドキュメントで確かめる（`go list -m -f '{{.Dir}}' go.laravel.com` の `docs/`）。
- **DB は Rails 版のものをそのまま使う。** スキーマの変更は列やテーブルの追加だけにして、Rails 版に戻せる状態を保つ。
- **Node と Vite は使わない。** 画面は `html/template` で描き、CSS は `public/css/` に置く。
- **日時は UTC で保存し、表示するときに日本時間にする。**

## はまりどころ

- パスワードの列は `encrypted_password`。フレームワークの既定は `password` に書こうとするので、`models.Users` で差し替えている。ログインすると Devise の `$2a$` のハッシュが `$2y$` に書き直されるが、Rails 版でもそのまま使える。
- 外部キーに `ON DELETE CASCADE` は付いていない。ブックマークなどを消すときは、ぶら下がる行をアプリ側で先に消す。
