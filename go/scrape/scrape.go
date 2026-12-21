// Package scrape は、ブックマークするページを取得して、タイトルと説明を読み取る。
package scrape

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

// ErrNoTitle は、ページは取得できたがタイトルがないことを表す。
var ErrNoTitle = errors.New("タイトルがない")

const maxBody = 5 << 20

type Page struct {
	Title       string
	Description string
}

// Client は、公開されているページだけを取得する。
//
// URL は投稿者が自由に決められるので、LAN やコンテナ内のアドレスには接続しない。
type Client struct {
	http *http.Client
}

func New() *Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: refusePrivate}
	return &Client{http: &http.Client{
		Timeout: 15 * time.Second,
		// Proxy は指定しない。プロキシを通すと、接続先を確かめられなくなる
		Transport: &http.Transport{
			DialContext:         dialer.DialContext,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: 5 * time.Second,
			IdleConnTimeout:     30 * time.Second,
		},
	}}
}

// refusePrivate は、名前解決が済んで接続する直前に呼ばれる。
// リダイレクト先にも、確認のあとで DNS の答えが変わった場合にも効く。
func refusePrivate(_, address string, _ syscall.RawConn) error {
	target, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(target.Addr()) {
		return fmt.Errorf("公開されていないアドレス: %s", target.Addr())
	}
	return nil
}

var (
	globalIPv6 = netip.MustParsePrefix("2000::/3")

	reserved = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("127.0.0.0/8"),
		netip.MustParsePrefix("169.254.0.0/16"),
		netip.MustParsePrefix("172.16.0.0/12"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("192.88.99.0/24"),
		netip.MustParsePrefix("192.168.0.0/16"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("224.0.0.0/4"),
		netip.MustParsePrefix("240.0.0.0/4"),

		// 2000::/3 のうち、公開のサーバーに使われないもの。IPv4 を埋め込む形式（6to4、Teredo）も含む
		netip.MustParsePrefix("2001::/23"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("2002::/16"),
		netip.MustParsePrefix("3fff::/20"),
	}
)

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.Is6() && !globalIPv6.Contains(ip) {
		return false
	}
	for _, prefix := range reserved {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// ValidURL は、ブックマークできる形の URL かどうか。
func ValidURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

func (c *Client) Fetch(ctx context.Context, raw string) (Page, error) {
	if !ValidURL(raw) {
		return Page{}, fmt.Errorf("URL の形が正しくない: %q", raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Bookmarks/1.0; +https://github.com/tabo-syu/bookmarks)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")

	res, err := c.http.Do(req)
	if err != nil {
		return Page{}, err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return Page{}, fmt.Errorf("ステータスが %s", res.Status)
	}
	return parse(io.LimitReader(res.Body, maxBody), res.Header.Get("Content-Type"))
}

func parse(body io.Reader, contentType string) (Page, error) {
	utf8, err := charset.NewReader(body, contentType)
	if errors.Is(err, io.EOF) {
		return Page{}, ErrNoTitle
	}
	if err != nil {
		return Page{}, err
	}
	doc, err := goquery.NewDocumentFromReader(utf8)
	if err != nil {
		return Page{}, err
	}

	title := clean(doc.Find("title").First().Text())
	if title == "" {
		return Page{}, ErrNoTitle
	}
	for _, name := range []string{"description", "twitter:description"} {
		if description := clean(meta(doc, name)); description != "" {
			return Page{title, description}, nil
		}
	}
	return Page{title, title}, nil
}

func meta(doc *goquery.Document, name string) string {
	return doc.Find("meta[name][content]").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return strings.EqualFold(s.AttrOr("name", ""), name)
	}).First().AttrOr("content", "")
}

// clean は、前後の空白と、DB に保存できない不正な文字を取り除く。
func clean(s string) string {
	return strings.TrimSpace(strings.ToValidUTF8(s, "\uFFFD"))
}
