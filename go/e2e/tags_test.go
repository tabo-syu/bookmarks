//go:build e2e

package e2e

import "testing"

func Testタグを作って名前を変えられる(t *testing.T) {
	b, _ := signUp(t)
	before, path := createTag(b)
	after := unique("改名後")

	page := b.Visit(path).Press("編集").WantStatus(200).Form("name").Set("name", after).Submit().WantStatus(200)

	page.WantText(after)
	page.WantNoText(before)
	b.Visit("/").WantText(after)
}

func Test名前が空のタグは作れない(t *testing.T) {
	b, _ := signUp(t)
	before := len(b.Visit("/").Doc.Find(`a[href^="/tags/"]`).Nodes)

	page := b.Visit("/tags/new").Form("name").Set("name", "").Submit()

	if page.Doc.Find(".text-danger").Length() == 0 {
		t.Errorf("エラーが出ていない: %.300s", page.Text())
	}
	if after := len(b.Visit("/").Doc.Find(`a[href^="/tags/"]`).Nodes); after != before {
		t.Error("タグが増えた")
	}
}

func Testタグを削除してもブックマークは残る(t *testing.T) {
	b, _ := signUp(t)
	tag, tagPath := createTag(b)
	title, path := createBookmark(b, tag)

	b.Visit(tagPath).Press("削除").WantStatus(200)

	b.Visit(tagPath).WantStatus(404)
	page := b.Visit(path).WantStatus(200)
	page.WantText(title)
	page.WantNoText(tag)
}

func Test他人のタグは編集も削除もできない(t *testing.T) {
	b, _ := signUp(t)

	page := b.Visit("/tags/1").WantStatus(200)
	if page.CanPress("編集") || page.CanPress("削除") {
		t.Error("他人のタグに編集か削除のリンクが出ている")
	}
	b.Visit("/tags/1/edit").WantStatus(404)
	b.Send("PATCH", "/tags/1", tagForm("乗っ取り")).WantStatus(404)
	b.Send("DELETE", "/tags/1", nil).WantStatus(404)

	b.Visit("/tags/1").WantStatus(200).WantText("既存タグ偶数")
}
