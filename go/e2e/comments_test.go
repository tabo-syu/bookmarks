//go:build e2e

package e2e

import "testing"

// commentMessage は、b の利用者が body とコメントしたときの通知の中身。
func commentMessage(b *Browser, bookmark, body string) string {
	b.t.Helper()
	page := b.Visit(bookmark)
	name := text(page.Doc.Find(`header nav a[href^="/users/"]`).First())
	url := page.Doc.Find("section h1 + a").AttrOr("href", "")
	return "**新しいコメントが投稿されました！**\n\n> " + name + ": " + body + "\n\n" + url
}

func Testコメントすると件数が増えDiscordに通知する(t *testing.T) {
	owner, _ := signUp(t)
	title, path := createBookmark(owner)
	b, name := signUp(t)

	page := addComment(b, path, "いい記事 <script>")

	page.WantText("いい記事 <script>", name)
	discord.Expect(t, commentMessage(b, path, "いい記事 <script>"))
	addComment(owner, path, "ありがとう")
	discord.Expect(t, commentMessage(owner, path, "ありがとう"))
	if card := b.Visit("/").Cards()[0]; card.Title != title || card.Comments != "コメント: 2件" {
		t.Errorf("一覧の先頭が %+v（期待: %s、コメント 2 件）", card, title)
	}
}

func Test空のコメントは後からも投稿できない(t *testing.T) {
	b, name := signUp(t)
	_, path := createBookmark(b)

	page := addComment(b, path, " \n ")

	if onRails { // 空のまま投稿され、通知も飛ぶ。Go 版で直す
		discord.Expect(t, "**新しいコメントが投稿されました！**\n\n> "+name+":  \r\n \n\n"+page.Doc.Find("section h1 + a").AttrOr("href", ""))
		return
	}
	page.WantText("コメントを入力してください。")
	if n := page.Doc.Find("article.list-group-item").Length(); n != 0 {
		t.Errorf("コメントが %d 件付いた", n)
	}
	discord.ExpectNone(t)
}

func Test自分のコメントだけ削除できる(t *testing.T) {
	owner, _ := signUp(t)
	_, path := createBookmark(owner)
	addComment(owner, path, "持ち主のコメント")
	discord.Expect(t, commentMessage(owner, path, "持ち主のコメント"))
	b, _ := signUp(t)
	page := addComment(b, path, "消すコメント")
	discord.Expect(t, commentMessage(b, path, "消すコメント"))

	if pressable(page.Comment("持ち主のコメント"), "削除").Length() > 0 {
		t.Error("他人のコメントに削除のリンクが出ている")
	}
	page = page.PressIn(page.Comment("消すコメント"), "削除").WantStatus(200)

	page.WantText("持ち主のコメント")
	page.WantNoText("消すコメント")
	if card := b.Visit("/").Cards()[0]; card.Comments != "コメント: 1件" {
		t.Errorf("削除後の一覧が %q（期待: 1 件）", card.Comments)
	}
}

func Test他人のコメントは削除できない(t *testing.T) {
	b, _ := signUp(t)

	// 既存ユーザーの、ブックマーク 30 へのコメント
	b.Send("DELETE", "/bookmarks/30/comments/1", nil).WantStatus(404)

	b.Visit("/bookmarks/30").WantText("既存のコメント")
}
