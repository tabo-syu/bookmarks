# Bookmarks

小規模なソーシャルブックマークアプリ。URL を投稿するとタイトルと説明を自動で取得し、タグとコメントを付けられる。新しい投稿とコメントは Discord に通知する。

| ディレクトリ | 中身 |
|---|---|
| [`go/`](go/) | 本番で動いている Laravel Go 版 |
| [`ruby/`](ruby/) | 2026 年 12 月まで本番だった Rails 版。戻すときのために残している |

本番は `compose.yml` に `compose.go.yml` を重ねて動かす。切り替え方は [`go/CUTOVER.md`](go/CUTOVER.md) を参照。
