//go:build e2e

package e2e

import (
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func Test投稿するとタイトルを取得しタグとコメントが付きDiscordに通知する(t *testing.T) {
	b, name := signUp(t)
	tag1, _ := createTag(b)
	tag2, _ := createTag(b)
	other, _ := createTag(b)
	url := site.Titled("日本語のタイトル &lt;b&gt;太字&lt;/b&gt;")
	total := b.Visit("/").Total()

	page := b.Visit("/bookmarks/new").Form("url").
		Set("url", url).Check(tag1).Check(tag2).Set("body", "最初の\nコメント").Submit().WantStatus(200)

	page.WantText("日本語のタイトル <b>太字</b>", url, name+" が ", "最初の コメント")
	if tags := page.Tags(); !slices.Contains(tags, tag1) || !slices.Contains(tags, tag2) || slices.Contains(tags, other) {
		t.Errorf("タグが %v（期待: %s と %s）", tags, tag1, tag2)
	}
	discord.Expect(t, "新しいブックマークが登録されました！\n"+url+"\nコメント : 最初の\r\nコメント")

	home := b.Visit("/")
	if got := home.Total(); got != total+1 {
		t.Errorf("件数が %d（期待: %d）", got, total+1)
	}
	card := home.Cards()[0]
	if card.Title != "日本語のタイトル <b>太字</b>" || card.URL != url || card.User != name || card.Comments != "コメント: 1件" {
		t.Errorf("一覧の先頭が %+v", card)
	}
}

func Test説明文はページのmetaから取る(t *testing.T) {
	b, _ := signUp(t)

	for _, c := range []struct{ name, meta, rails, want string }{
		{"meta がある", `<meta name="description" content="ページの説明 &amp; 続き">`, "ページの説明 & 続き", "ページの説明 & 続き"},
		{"meta がなければタイトル", ``, "題名", "題名"},
		// Rails 版は name が description で終わる meta をすべてつなげるので、二重になる。Go 版で直す
		{"twitter:description もある", `<meta name="description" content="説明"><meta name="twitter:description" content="説明">`, "説明説明", "説明"},
	} {
		t.Run(c.name, func(t *testing.T) {
			url := site.HTML("<html><head><title>題名</title>" + c.meta + "</head></html>")

			page := b.On(t).Visit("/bookmarks/new").Form("url").Set("url", url).Submit().WantStatus(200)

			discord.Expect(t, "新しいブックマークが登録されました！\n"+url)
			want := c.want
			if onRails {
				want = c.rails
			}
			if got := text(page.Doc.Find("section p").First()); got != want {
				t.Errorf("説明文が %q（期待: %q）", got, want)
			}
		})
	}
}

func Testタイトルのないページは登録できない(t *testing.T) {
	b, _ := signUp(t)
	total := b.Visit("/").Total()

	page := b.Visit("/bookmarks/new").Form("url").Set("url", site.HTML("<p>本文だけ</p>")).Submit()

	if !onRails { // Rails 版は理由を表示しない
		page.WantText("ページのタイトルを取得できませんでした。")
	}
	if got := b.Visit("/").Total(); got != total {
		t.Errorf("件数が %d から %d に変わった", total, got)
	}
	discord.ExpectNone(t)
}

func Test空のコメントは投稿されない(t *testing.T) {
	b, _ := signUp(t)

	_, path := createBookmark(b) // コメント欄は空のまま。通知にもコメントは付かない

	if n := b.Visit(path).Doc.Find("article.list-group-item").Length(); n != 0 {
		t.Errorf("コメントが %d 件付いた", n)
	}
}

func Test転送先のページのタイトルを取得する(t *testing.T) {
	b, _ := signUp(t)
	url := site.Redirect(site.Titled("転送先の題名"))

	page := b.Visit("/bookmarks/new").Form("url").Set("url", url).Submit().WantStatus(200)

	page.WantText("転送先の題名", url)
	discord.Expect(t, "新しいブックマークが登録されました！\n"+url)
}

func Test取得できないURLは登録できない(t *testing.T) {
	b, _ := signUp(t)
	total := b.Visit("/").Total()

	for name, url := range map[string]string{
		"空":        "",
		"URL でない":  "ただの文字",
		"404":      "http://site.example/nothing",
		"500":      site.add(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "<title>エラー</title>", 500) }),
		"存在しないホスト": "http://no-such-host.example/",
		"http 以外":  "ftp://site.example/",
		"スクリプト":    "javascript:alert(1)",
		"ファイル":     "file:///etc/passwd",
	} {
		t.Run(name, func(t *testing.T) { wantRejected(b.On(t), url) })
	}

	if got := b.Visit("/").Total(); got != total {
		t.Errorf("件数が %d から %d に変わった", total, got)
	}
}

func Test登録に失敗しても入力した内容が残る(t *testing.T) {
	b, _ := signUp(t)
	tag, _ := createTag(b)
	other, _ := createTag(b)

	form := b.Visit("/bookmarks/new").Form("url").Set("url", "ただの文字").Set("body", "消えないで").Check(tag).Submit().Form("url")

	if got := form.Value("body"); strings.TrimSpace(got) != "消えないで" {
		t.Errorf("コメントが %q になった", got)
	}
	if !form.Checked(tag) || form.Checked(other) {
		t.Errorf("タグの選択が変わった（%v、%v）", form.Checked(tag), form.Checked(other))
	}
}

func TestDiscordに通知できなくても投稿は完了する(t *testing.T) {
	if onRails {
		t.Skip("Rails 版は、保存したあとで 500 になる")
	}
	b, _ := signUp(t)
	title := unique("障害中の記事")
	url := site.Titled(title)
	discord.down.Store(true)
	defer discord.down.Store(false)

	page := b.Visit("/bookmarks/new").Form("url").Set("url", url).Submit().WantStatus(200)
	page.WantText(title)

	page.Form("body").Set("body", "障害中のコメント").Submit().WantStatus(200).WantText("障害中のコメント")
}

func Test内部のアドレスには接続しない(t *testing.T) {
	b, _ := signUp(t)
	hits := intranet.Hits()
	ips, err := net.LookupHost("intranet.example")
	if err != nil {
		t.Fatal(err)
	}

	for name, url := range map[string]string{
		"内部のホスト名":        "http://intranet.example/",
		"内部の IP アドレス":    "http://" + ips[0] + "/",
		"IPv4 射影 IPv6":   "http://[::ffff:" + ips[0] + "]/",
		"ループバック":         "http://127.0.0.1:3000/",
		"公開サイトからの転送":     site.Redirect("http://intranet.example/"),
		"クラウドのメタデータサーバー": "http://169.254.169.254/",
	} {
		t.Run(name, func(t *testing.T) { wantRejected(b.On(t), url) })
	}

	if got := intranet.Hits(); got != hits {
		t.Errorf("内部のサーバーに %d 回接続した", got-hits)
	}
}

func wantRejected(b *Browser, url string) {
	b.t.Helper()
	page := b.Visit("/bookmarks/new").Form("url").Set("url", url).Submit()
	page.WantText("無効なURL")
	if got := page.Form("url").Value("url"); got != url {
		b.t.Errorf("入力した URL が %q になっている（期待: %q）", got, url)
	}
	discord.ExpectNone(b.t)
}

func Test編集するとURLとタグが変わりタイトルは変わらない(t *testing.T) {
	b, _ := signUp(t)
	before, _ := createTag(b)
	after, _ := createTag(b)
	title, path := createBookmark(b, before)
	addComment(b, path, "残るコメント")
	discord.Expect(t, commentMessage(b, path, "残るコメント"))
	newURL := site.Titled("別の題名")

	form := b.Visit(path).Press("編集").WantStatus(200).Form("url")
	page := form.Set("url", newURL).Uncheck(before).Check(after).Submit().WantStatus(200)

	page.WantText(title, newURL, after, "残るコメント")
	page.WantNoText(before, "別の題名")
	discord.ExpectNone(t)
}

func Test不正なURLには編集できない(t *testing.T) {
	b, _ := signUp(t)
	_, path := createBookmark(b)
	before := b.Visit(path).Text()

	page := b.Visit(path+"/edit").Form("url").Set("url", "ただの文字").Submit()

	if page.Doc.Find(".text-danger").Length() == 0 {
		t.Errorf("エラーが出ていない: %.300s", page.Text())
	}
	if after := b.Visit(path).Text(); after != before {
		t.Errorf("変更された\n前: %s\n後: %s", before, after)
	}
}

func Test削除するとブックマークが消えタグは残る(t *testing.T) {
	b, _ := signUp(t)
	tag, tagPath := createTag(b)
	title, path := createBookmark(b, tag)
	addComment(b, path, "一緒に消えるコメント")
	discord.Expect(t, commentMessage(b, path, "一緒に消えるコメント"))
	total := b.Visit("/").Total()

	page := b.Visit(path).Press("削除").WantStatus(200)

	if page.Path != "/" || page.Total() != total-1 {
		t.Errorf("削除後の画面が %s、%d 件（期待: / 、%d 件）", page.Path, page.Total(), total-1)
	}
	page.WantNoText(title)
	b.Visit(path).WantStatus(404)
	if got := b.Visit(tagPath).WantStatus(200).Total(); got != 0 {
		t.Errorf("タグのページに %d 件残っている", got)
	}
}

func Test他人のブックマークは編集も削除もできない(t *testing.T) {
	owner, _ := signUp(t)
	_, path := createBookmark(owner)
	before := newBrowser(t).Visit(path).Text()

	other, _ := signUp(t)
	page := other.Visit(path).WantStatus(200)
	if page.CanPress("編集") || page.CanPress("削除") {
		t.Error("他人のブックマークに編集か削除のリンクが出ている")
	}
	other.Visit(path + "/edit").WantStatus(404)
	other.Send("PATCH", path, bookmarkForm("https://example.com/changed")).WantStatus(404)
	other.Send("DELETE", path, nil).WantStatus(404)

	if after := newBrowser(t).Visit(path).Text(); after != before {
		t.Errorf("変更された\n前: %s\n後: %s", before, after)
	}
}

func Test一覧は新しい順に12件ずつ並ぶ(t *testing.T) {
	b, _ := signUp(t)
	tag, tagPath := createTag(b)
	var want []string
	for range 13 {
		title, _ := createBookmark(b, tag)
		want = append([]string{title}, want...)
	}

	for _, path := range []string{"/", tagPath} {
		page := b.Visit(path)
		if got := page.Titles(); !slices.Equal(got, want[:12]) {
			t.Errorf("%s の 1 ページ目が %v（期待: %v）", path, got, want[:12])
		}
		next := page.Doc.Find(`.pagination a[href*="page=2"]`)
		if next.Length() == 0 {
			t.Fatalf("%s に 2 ページ目へのリンクがない", path)
		}
		if got := b.Visit(next.First().AttrOr("href", "")).WantStatus(200).Titles(); len(got) == 0 || got[0] != want[12] {
			t.Errorf("%s の 2 ページ目が %v（期待する先頭: %s）", path, got, want[12])
		}
	}
	if got := b.Visit(tagPath).Total(); got != 13 {
		t.Errorf("タグのページの件数が %d（期待: 13）", got)
	}
}

func Test移行前のデータがそのまま表示される(t *testing.T) {
	guest := newBrowser(t)

	page := guest.Visit("/users/1").WantStatus(200)
	page.WantText("既存ユーザー のブックマーク", "既存タグ偶数", "既存タグ奇数")
	if got := page.Total(); got != 30 {
		t.Errorf("件数が %d（期待: 30）", got)
	}
	cards := page.Cards()
	if len(cards) != 12 {
		t.Fatalf("1 ページ目が %d 件（期待: 12）", len(cards))
	}
	want := Card{Path: "/bookmarks/30", Title: "既存ブックマーク 30", URL: "https://example.com/30", User: "既存ユーザー",
		Time: "2024/04/01 00:30", Tags: []string{"既存タグ偶数"}, Comments: "コメント: 1件"}
	if fmt.Sprint(cards[0]) != fmt.Sprint(want) {
		t.Errorf("先頭が違う\n got: %+v\nwant: %+v", cards[0], want)
	}

	if got := guest.Visit("/users/1?page=3").Titles(); len(got) != 6 || got[5] != "既存ブックマーク 1" {
		t.Errorf("3 ページ目が %v", got)
	}
	if got := guest.Visit("/tags/2"); got.Total() != 15 || got.Titles()[0] != "既存ブックマーク 29" {
		t.Errorf("タグのページが %d 件、先頭 %v", got.Total(), got.Titles())
	}

	guest.Visit("/bookmarks/30").WantText("既存ブックマーク 30", "既存の説明 30", "既存ユーザー が 2024/04/01 00:30 に登録", "既存のコメント", "2024/04/01 09:00")
}

func Test存在しないページは404になる(t *testing.T) {
	b, _ := signUp(t)
	for _, path := range []string{"/bookmarks/999999", "/tags/999999", "/users/999999", "/bookmarks/999999/edit"} {
		b.Visit(path).WantStatus(404)
	}
}
