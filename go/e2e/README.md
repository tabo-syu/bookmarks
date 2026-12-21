# E2E テスト

動いているアプリを外から HTTP で操作するテスト。Rails 版と Go 版の両方に同じものを流し、移行しても動きが変わらないことを確かめる。

```bash
./run.sh rails              # Rails 版で全件
./run.sh go                 # Go 版で全件
./run.sh rails 'コメント'   # テスト名の正規表現で絞る
```

必要なのは Docker と Go。Rails 版は gem を本番用イメージから使うので、先にリポジトリのルートで `docker compose build app` を実行しておく。

## しくみ

- 使い捨てのコンテナで、DB、アプリ、テストを動かす。外部のネットワークには出ない。
- テスト自身が、ブックマークされる側の Web サイト（`site.example`）、読まれてはいけない LAN 内のサーバー（`intranet.example`）、Discord の API（`discord.example`）の役も兼ねる。
- DB は `testdata/schema.sql`（Rails が作ったスキーマのダンプ）と `testdata/seed.sql`（移行前からあるデータの代わり）から始める。Go 版も同じ状態から始め、本番の移行と同じ条件にする。

## 書き方

- 画面に出るものと Discord への通知だけを見る。ステータスコードは、404 のように利用者にとって意味のあるものだけを見る。
- フォームの項目は `user[name]` も `name` も同じ `"name"` として扱うので、テストは Rails と Go の違いを気にしなくてよい。
- 移行で意図して変える動きだけ、`onRails` で期待値を分ける。
