# Rails 版から Go 版への切り替え

本番のフォルダで実行する。`compose.go.yml` を重ねると、nginx のいた `web` が Go 版に替わり、Rails 版の `app` は起動しなくなる。Cloudflare Tunnel の設定は変えない。

DB はそのまま使う。Go 版は起動するときに `sessions` と `migrations` のテーブルと `users.remember_token` 列を足すが、Rails 版の動きには影響しない。

## 1. 準備（止めずにできる）

`.env` に次の 4 つを足す。

| 変数 | 値 |
|---|---|
| `APP_KEY` | `base64:` に、`head -c 32 /dev/urandom \| base64` の結果をつなげたもの。Cookie の暗号化に使うので、一度決めたら変えない |
| `APP_URL` | 公開している URL。違うホスト名へのアクセスは 400 になる |
| `DISCORD_TOKEN` | `docker compose exec app bin/rails credentials:show` に出る `discord.token` |
| `DISCORD_CHANNEL_ID` | 同じく `discord.channel_id` |

イメージを作っておく。

```bash
docker compose -f compose.yml -f compose.go.yml build web
```

## 2. 切り替え（数秒止まる）

```bash
# DB のバックアップ。戻すときに要るのは、Go 版がデータを壊したときだけ
umask 077
docker compose exec -T db sh -c 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > ~/bookmarks-before-go.dump

docker compose stop app
docker compose -f compose.yml -f compose.go.yml up -d
```

利用者は、全員が一度ログインし直すことになる。

稼働中の DB コンテナが `postgres:latest`（16.2）のままなら、このとき `postgres:16-bookworm` に入れ替わり、DB も再起動する。同じ 16 系なので、データはそのまま使える。

## 3. 確認

- トップページ、ログイン、投稿、Discord への通知、削除
- `docker compose logs web` にエラーがないこと

問題がなければ `.env` に次の行を足す。以後は `-f` を付けない `docker compose up -d` でも Go 版が動く。足すまでは、`-f` を付け忘れると Rails 版に戻るので注意する。

```bash
COMPOSE_FILE=compose.yml:compose.go.yml
```

## 戻すとき

`.env` に `COMPOSE_FILE` を足していたら消して、次を実行する。

```bash
docker compose up -d
```

Go 版で登録したユーザー、投稿、パスワードは、Rails 版でもそのまま使える。
