//go:build e2e

package e2e

import (
	"fmt"
	"testing"
)

// テストは 1 つの DB を使い回すので、名前がぶつからないように通し番号を付ける。
var serial int

func unique(prefix string) string {
	serial++
	return fmt.Sprintf("%s%d", prefix, serial)
}

// signUp は、新しいユーザーを登録し、ログイン済みのブラウザと名前を返す。
func signUp(t *testing.T) (*Browser, string) {
	t.Helper()
	t.Cleanup(func() { discord.ExpectNone(t) }) // 残った通知を次のテストに持ち越さない
	b, name := newBrowser(t), unique("利用者")
	page := b.Visit("/users/sign_up").WantStatus(200).
		Form("name").Set("name", name).Set("password", "password").Set("password_confirmation", "password").
		Submit().WantStatus(200)
	if !page.LoggedIn() {
		t.Fatalf("登録してもログインしていない: %.300s", page.Text())
	}
	return b, name
}

func signIn(b *Browser, name, password string) *Page {
	b.t.Helper()
	return b.Visit("/users/sign_in").WantStatus(200).
		Form("name").Set("name", name).Set("password", password).Submit()
}

// createTag は、タグを作って名前とページのパスを返す。
func createTag(b *Browser) (name, path string) {
	b.t.Helper()
	name = unique("タグ")
	page := b.Visit("/tags/new").WantStatus(200).Form("name").Set("name", name).Submit().WantStatus(200)
	page.WantText(name)
	return name, page.Path
}

// createBookmark は、ブックマークを作ってタイトルとページのパスを返す。
func createBookmark(b *Browser, tags ...string) (title, path string) {
	b.t.Helper()
	title = unique("記事")
	url := site.Titled(title)
	form := b.Visit("/bookmarks/new").WantStatus(200).Form("url").Set("url", url)
	for _, tag := range tags {
		form.Check(tag)
	}
	page := form.Submit().WantStatus(200)
	page.WantText(title)
	discord.Expect(b.t, "新しいブックマークが登録されました！\n"+url)
	return title, page.Path
}

// addComment は、ブックマークのページからコメントする。
func addComment(b *Browser, bookmark, body string) *Page {
	b.t.Helper()
	return b.Visit(bookmark).WantStatus(200).Form("body").Set("body", body).Submit().WantStatus(200)
}
