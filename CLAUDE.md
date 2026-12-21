# CLAUDE.md

このリポジトリで作業する Claude Code（および他の AI アシスタント）向けのガイド。

## このアプリについて

小規模なソーシャルブックマークアプリ。ユーザーは**名前とパスワードのみ**で登録し（メールアドレスなし）、
URL を投稿するとタイトルと説明を自動で取得する。ブックマークにはタグとコメントを付けられ、
新規ブックマークとコメントは Discord に通知する。UI は**日本語のみ**、日時は日本時間で表示する。

## 構成

```
go/              本番で動いている Laravel Go 版。go/README.md を先に読む
go/e2e/          アプリを外から HTTP で操作するテスト。両方の版に同じものを流せる
ruby/            以前の Rails 版。戻すときのために残している。ruby/CLAUDE.md を参照
compose.yml      本番の構成（Rails 版）。db と cloudflared は Go 版でも使う
compose.go.yml   compose.yml に重ねて、Go 版で動かすための上書き
backup.sh        DB のボリュームを ./backup/ に固める（今は定期実行されていない）
```

**機能の追加や修正は `go/` に入れる。** `ruby/` は、戻したときに動く状態を保つ以外は変えない。
DB は両方の版で共有しているので、スキーマの変更は列やテーブルの追加だけにする。

## 規約

- 変更は PR を作って進める。後から読んで経緯が分かるように、何をなぜ変え、どう確かめたかを書く。
- コミットと PR の件名は Conventional Commits + gitmoji + 日本語。

  ```
  feat: 🎸 コメントが空のとき、コメントを投稿しないように
  fix: 🐛 favicon を読み込めるように修正
  chore: 🤖 DB の volume のバックアップスクリプトを作成
  ```

- **公開リポジトリなので、秘密の値、本番の公開 URL、本番のデータを入れない。**

## 確認のしかた

```bash
cd go && go vet ./... && go test ./...   # 単体テスト
go/e2e/run.sh go                         # E2E テスト（全件で 30 秒ほど）
go/e2e/run.sh rails                      # 同じテストを Rails 版に流す
```

テストや Lint の CI は存在しない。プッシュ前にローカルで確認し、**実際に実行せずに「テストが通った」と
報告しないこと。** `.github/workflows/claude.yaml` は、issue や PR で `@claude` がメンションされたときに
`anthropics/claude-code-action` を実行するだけ。

## 本番環境

`compose.yml` に `compose.go.yml` を重ねて動かす。本番の `.env` では `COMPOSE_FILE` で指定してあるので、
`docker compose up -d --build` で Go 版がビルドされて入れ替わる。ホストにはポートを公開せず、
Cloudflare Tunnel（`cloudflared`）が `http://web:80` に転送する。TLS は Cloudflare が終端する。
必要な `.env` の変数と、Rails 版への戻し方は `go/CUTOVER.md` を参照。

DB のボリューム名は、フォルダ名（`bookmarks-rails`）から決まる。フォルダ名を変えると、空の DB で起動してしまう。
