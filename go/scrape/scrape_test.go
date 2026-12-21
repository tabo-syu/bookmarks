package scrape

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"golang.org/x/text/encoding/japanese"
)

func Test公開されているアドレスだけを許す(t *testing.T) {
	for address, want := range map[string]bool{
		"8.8.8.8":              true,
		"172.15.255.255":       true,
		"172.32.0.1":           true,
		"2606:4700::1111":      true,
		"2001:200::1":          true,
		"127.0.0.1":            false,
		"10.1.2.3":             false,
		"172.16.0.1":           false,
		"172.31.255.255":       false,
		"192.168.1.1":          false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"255.255.255.255":      false,
		"::":                   false,
		"::1":                  false,
		"::ffff:192.168.1.1":   false,
		"::192.168.1.1":        false,
		"64:ff9b::c0a8:101":    false, // NAT64 で 192.168.1.1
		"2002:c0a8:101::1":     false, // 6to4 で 192.168.1.1
		"2001::1":              false,
		"fd00::1":              false,
		"fe80::1%eth0":         false,
		"2606:4700::1111%eth0": false,
		"ff02::1":              false,
	} {
		if got := isPublic(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s が %v（期待: %v）", address, got, want)
		}
	}
}

func Test内部のサーバーには接続しない(t *testing.T) {
	connected := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { connected = true }))
	defer server.Close()

	_, err := New().Fetch(t.Context(), server.URL)

	if err == nil || !strings.Contains(err.Error(), "公開されていないアドレス") {
		t.Errorf("エラーが %v", err)
	}
	if connected {
		t.Error("接続してしまった")
	}
}

func Testタイトルと説明を読み取る(t *testing.T) {
	sjis, err := japanese.ShiftJIS.NewEncoder().String(`<title>日本語の題名</title><meta name="description" content="説明文">`)
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		html, contentType string
		want              Page
	}{
		"前後の空白は除く":                   {"<title>\n  題名 \n</title>", "", Page{"題名", "題名"}},
		"本文の SVG の title は使わない":      {"<head><title>題名</title></head><svg><title>図</title></svg>", "", Page{"題名", "題名"}},
		"大文字の Description も読む":       {`<title>題名</title><meta name="Description" content="説明">`, "", Page{"題名", "説明"}},
		"description を優先する":          {`<title>題名</title><meta name="twitter:description" content="短い"><meta name="description" content="説明">`, "", Page{"題名", "説明"}},
		"twitter:description だけでもよい": {`<title>題名</title><meta name="twitter:description" content="短い">`, "", Page{"題名", "短い"}},
		"空の description は使わない":       {`<title>題名</title><meta name="description" content=" ">`, "", Page{"題名", "題名"}},
		"Shift_JIS（ヘッダーで指定）":         {sjis, "text/html; charset=Shift_JIS", Page{"日本語の題名", "説明文"}},
		"Shift_JIS（meta で指定）":        {`<meta charset="Shift_JIS">` + sjis, "text/html", Page{"日本語の題名", "説明文"}},
		"不正なバイトは置き換える":               {"<title>a\xffb</title>", "text/html; charset=utf-8", Page{"a\uFFFDb", "a\uFFFDb"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := parse(strings.NewReader(c.html), c.contentType)
			if err != nil || got != c.want {
				t.Errorf("got: %+v, %v\nwant: %+v", got, err, c.want)
			}
		})
	}
}

func Testタイトルがなければそう分かるエラーにする(t *testing.T) {
	for _, html := range []string{"", "<p>本文</p>", "<title> </title>", "%PDF-1.7 \x00\x01"} {
		if _, err := parse(strings.NewReader(html), ""); !errors.Is(err, ErrNoTitle) {
			t.Errorf("%q のエラーが %v", html, err)
		}
	}
}

func Test登録できるURLはhttpとhttpsだけ(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://example.com/":       true,
		"http://example.com:8080/?a": true,
		"https://例え.jp/日本語":          true,
		"":                           false,
		"ただの文字":                      false,
		"example.com":                false,
		"https://":                   false,
		"javascript:alert(1)":        false,
		"file:///etc/passwd":         false,
		"ftp://example.com/":         false,
	} {
		if got := ValidURL(raw); got != want {
			t.Errorf("%q が %v（期待: %v）", raw, got, want)
		}
	}
}
