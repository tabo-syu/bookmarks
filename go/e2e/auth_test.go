//go:build e2e

package e2e

import (
	"net/http"
	"net/url"
	"testing"
)

func Test登録するとログインした状態になる(t *testing.T) {
	b, name := signUp(t)

	page := b.Visit("/").WantStatus(200)
	page.WantText(name)
	if page.CanPress("ログイン") || page.CanPress("ユーザー登録") {
		t.Error("ログイン中なのにログインや登録のリンクが出ている")
	}
}

func Test名前かパスワードが空だと登録できない(t *testing.T) {
	for _, in := range [][2]string{{"", "password"}, {unique("利用者"), ""}} {
		b := newBrowser(t)
		b.Visit("/users/sign_up").
			Form("name").Set("name", in[0]).Set("password", in[1]).Set("password_confirmation", in[1]).Submit()
		if b.Visit("/").LoggedIn() {
			t.Errorf("名前 %q、パスワード %q で登録できた", in[0], in[1])
		}
	}
}

func Test使われている名前では登録できない(t *testing.T) {
	_, name := signUp(t)

	b := newBrowser(t)
	page := b.Visit("/users/sign_up").
		Form("name").Set("name", name).Set("password", "another").Set("password_confirmation", "another").Submit()
	if b.Visit("/").LoggedIn() {
		t.Error("同じ名前で登録できた")
	}
	if !onRails { // Rails 版は 500 になる
		page.WantText("このユーザー名はすでに使われています。")
	}
	if !signIn(newBrowser(t), name, "password").LoggedIn() {
		t.Error("元のユーザーがログインできなくなった")
	}
}

func Test確認用のパスワードが違うと登録できない(t *testing.T) {
	b := newBrowser(t)
	page := b.Visit("/users/sign_up").
		Form("name").Set("name", unique("利用者")).Set("password", "password").Set("password_confirmation", "passw0rd").Submit()

	if onRails { // 確かめずに登録してしまう。Go 版で直す
		if !page.LoggedIn() {
			t.Error("Rails 版の動きが変わった")
		}
		return
	}
	page.WantText("確認用のパスワードが一致しません。")
	if b.Visit("/").LoggedIn() {
		t.Error("確認用のパスワードが違うのに登録できた")
	}
}

func Testログイン中はログイン画面を開けない(t *testing.T) {
	b, _ := signUp(t)
	for _, path := range []string{"/users/sign_in", "/users/sign_up"} {
		if page := b.Visit(path); page.Path != "/" {
			t.Errorf("%s が開いた（%s）", path, page.Path)
		}
	}
}

func Test移行前のパスワードでログインできる(t *testing.T) {
	// 2 回目は、1 回目のログインでハッシュが書き換えられていても通ることを見る
	for range 2 {
		page := signIn(newBrowser(t), "既存ユーザー", "existing-password").WantStatus(200)
		if !page.LoggedIn() {
			t.Fatalf("ログインできない: %.300s", page.Text())
		}
		page.WantText("既存ユーザー")
	}
}

func Testパスワードか名前が違うとログインできない(t *testing.T) {
	for _, in := range [][2]string{{"既存ユーザー", "wrong"}, {"いない人", "existing-password"}, {"既存ユーザー", ""}} {
		b := newBrowser(t)
		page := signIn(b, in[0], in[1])
		if page.LoggedIn() || b.Visit("/").LoggedIn() {
			t.Errorf("名前 %q、パスワード %q でログインできた", in[0], in[1])
		}
		if page.Doc.Find("input[type=password]").Length() == 0 {
			t.Errorf("ログイン画面に戻っていない: %.300s", page.Text())
		}
	}
}

func Testログインの失敗が続くと待たせる(t *testing.T) {
	if onRails {
		t.Skip("Rails 版に回数の制限はない")
	}
	_, name := signUp(t)
	b := newBrowser(t)
	for range 10 {
		signIn(b, name, "wrong").WantText("ユーザー名またはパスワードが違います。")
	}
	signIn(b, name, "password").WantText("秒後にもう一度試してください。")

	if !signIn(newBrowser(t), "既存ユーザー", "existing-password").LoggedIn() {
		t.Error("別のユーザーまでログインできなくなった")
	}
}

func TestCookieはJavaScriptや平文の通信から読めない(t *testing.T) {
	b, _ := signUp(t)
	for name, c := range b.cookies {
		if name == "XSRF-TOKEN" { // JavaScript が読むためのもの
			continue
		}
		if !c.HttpOnly || (!onRails && !c.Secure) {
			t.Errorf("%s の HttpOnly が %v、Secure が %v", name, c.HttpOnly, c.Secure)
		}
	}
}

func Testログアウトできる(t *testing.T) {
	b, _ := signUp(t)

	b.Visit("/").Press("ログアウト").WantStatus(200)
	if b.Visit("/").LoggedIn() {
		t.Error("ログアウトしてもログインしたまま")
	}
}

func Testログインを記憶するとブラウザを開き直してもログインしている(t *testing.T) {
	_, name := signUp(t)
	b := newBrowser(t)
	form := b.Visit("/users/sign_in").Form("name").Set("name", name).Set("password", "password")
	for i, f := range form.fields {
		if f.is("remember_me") {
			form.fields[i].on = true
		}
	}
	form.Submit()

	b.Restart()
	if !b.Visit("/").LoggedIn() {
		t.Error("ログインが記憶されていない")
	}
}

func Test未ログインで見られるのは参照するページだけ(t *testing.T) {
	guest := newBrowser(t)
	for _, path := range []string{"/", "/bookmarks", "/bookmarks/30", "/tags", "/tags/1", "/users/1"} {
		guest.Visit(path).WantStatus(200)
	}

	for _, path := range []string{"/bookmarks/new", "/bookmarks/30/edit", "/tags/new", "/tags/1/edit"} {
		if page := guest.Visit(path); page.Path != "/users/sign_in" {
			t.Errorf("%s がログイン画面に移らない（%s）", path, page.Path)
		}
	}
}

func Test未ログインでは何も変更できない(t *testing.T) {
	guest := newBrowser(t)
	before := guest.Visit("/bookmarks/30").Text()
	total := guest.Visit("/").Total()

	for _, req := range []struct {
		method, path string
		form         url.Values
	}{
		{"POST", "/bookmarks", bookmarkForm(site.Titled("未ログインの投稿"))},
		{"PATCH", "/bookmarks/30", bookmarkForm("https://example.com/changed")},
		{"DELETE", "/bookmarks/30", nil},
		{"POST", "/bookmarks/30/comments", commentForm("未ログインのコメント")},
		{"DELETE", "/bookmarks/30/comments/1", nil},
		{"PATCH", "/tags/1", tagForm("変更")},
		{"DELETE", "/tags/1", nil},
	} {
		if page := guest.Send(req.method, req.path, req.form); page.Path != "/users/sign_in" {
			t.Errorf("%s %s がログイン画面に移らない（%d %s）", req.method, req.path, page.Status, page.Path)
		}
	}

	if after := guest.Visit("/bookmarks/30").Text(); after != before {
		t.Errorf("ブックマークが変わった\n前: %s\n後: %s", before, after)
	}
	if got := guest.Visit("/").Total(); got != total {
		t.Errorf("件数が %d から %d に変わった", total, got)
	}
	discord.ExpectNone(t)
}

// 直接送るリクエストには、Rails と Go の両方の項目名を入れておく。

func bookmarkForm(u string) url.Values { return url.Values{"bookmark[url]": {u}, "url": {u}} }
func commentForm(body string) url.Values {
	return url.Values{"comment[body]": {body}, "body": {body}}
}
func tagForm(name string) url.Values { return url.Values{"tag[name]": {name}, "name": {name}} }

func Test他のサイトから送られたリクエストは受け付けない(t *testing.T) {
	b, _ := signUp(t)
	name := unique("偽造")

	// ログイン中の Cookie は付くが、CSRF トークンを知らない
	b.request(http.MethodPost, mustParse(t, baseURL+"/tags"), tagForm(name), "")

	b.Visit("/").WantNoText(name)
}
