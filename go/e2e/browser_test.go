//go:build e2e

package e2e

import (
	"cmp"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Browser は、1 人の利用者のブラウザ。Cookie を覚え、リダイレクトをたどる。
//
// 本番では Cloudflare が TLS を終端するので、アプリには https で開かれているように見せる。
type Browser struct {
	t       *testing.T
	cookies map[string]*http.Cookie
}

func newBrowser(t *testing.T) *Browser {
	return &Browser{t: t, cookies: map[string]*http.Cookie{}}
}

// On は、同じブラウザをサブテストの中で使えるようにする。
func (b *Browser) On(t *testing.T) *Browser { return &Browser{t: t, cookies: b.cookies} }

// Restart は、ブラウザを閉じて開き直す。期限のない Cookie は消える。
func (b *Browser) Restart() {
	for name, c := range b.cookies {
		if c.MaxAge == 0 && c.Expires.IsZero() {
			delete(b.cookies, name)
		}
	}
}

// Visit は、ページを開く。
func (b *Browser) Visit(path string) *Page {
	b.t.Helper()
	return b.request(http.MethodGet, mustParse(b.t, baseURL).JoinPath("/").ResolveReference(mustParse(b.t, path)), nil, "")
}

// Send は、画面にないリクエストを直接送る。画面の部品を隠すだけでなく、サーバー側でも拒否しているかを試すのに使う。
func (b *Browser) Send(method, path string, form url.Values) *Page {
	b.t.Helper()
	token, _ := b.Visit("/").Doc.Find(`meta[name="csrf-token"]`).Attr("content")
	if token == "" {
		b.t.Fatal("csrf-token の meta タグがない")
	}
	return b.request(method, mustParse(b.t, baseURL).ResolveReference(mustParse(b.t, path)), form, token)
}

func (b *Browser) request(method string, to *url.URL, form url.Values, csrfToken string) *Page {
	b.t.Helper()
	client := &http.Client{
		Timeout:       20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	for range 10 {
		to.Scheme = "http"
		req, err := http.NewRequest(method, to.String(), strings.NewReader(form.Encode()))
		if err != nil {
			b.t.Fatal(err)
		}
		req.Header.Set("Accept", "text/html")
		req.Header.Set("X-Forwarded-Proto", "https")
		if method != http.MethodGet {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", "https://"+to.Host)
			if csrfToken != "" {
				req.Header.Set("X-CSRF-Token", csrfToken)
			}
		}
		for _, c := range b.cookies {
			req.AddCookie(c)
		}

		res, err := client.Do(req)
		if err != nil {
			b.t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			b.t.Fatal(err)
		}
		for _, c := range res.Cookies() {
			if c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(time.Now())) {
				delete(b.cookies, c.Name)
			} else {
				b.cookies[c.Name] = c
			}
		}

		if location := res.Header.Get("Location"); location != "" && res.StatusCode/100 == 3 {
			next := to.ResolveReference(mustParse(b.t, location))
			if next.Host != to.Host {
				b.t.Fatalf("アプリの外へ転送された: %s", next)
			}
			method, to, form = http.MethodGet, next, nil
			continue
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
		if err != nil {
			b.t.Fatal(err)
		}
		return &Page{Browser: b, Status: res.StatusCode, Path: cmp.Or(to.Path, "/"), Doc: doc}
	}
	b.t.Fatal("リダイレクトが終わらない")
	return nil
}

// Page は、開いているページ。
type Page struct {
	*Browser
	Status int
	Path   string
	Doc    *goquery.Document
}

// Text は、画面に出る文字。連続する空白は 1 つにまとめる。
func (p *Page) Text() string { return text(p.Doc.Find("body")) }

func text(s *goquery.Selection) string { return strings.Join(strings.Fields(s.Text()), " ") }

// WantStatus は、ステータスコードを確かめて、自分を返す。
func (p *Page) WantStatus(want int) *Page {
	p.t.Helper()
	if p.Status != want {
		p.t.Fatalf("%s のステータスが %d（期待: %d）: %.300s", p.Path, p.Status, want, p.Text())
	}
	return p
}

// WantText は、画面にすべての文字が出ていることを確かめる。
func (p *Page) WantText(wants ...string) {
	p.t.Helper()
	for _, want := range wants {
		if !strings.Contains(p.Text(), want) {
			p.t.Errorf("%s に %q がない: %.500s", p.Path, want, p.Text())
		}
	}
}

// WantNoText は、画面にどの文字も出ていないことを確かめる。
func (p *Page) WantNoText(unwanted ...string) {
	p.t.Helper()
	for _, s := range unwanted {
		if strings.Contains(p.Text(), s) {
			p.t.Errorf("%s に %q が出ている", p.Path, s)
		}
	}
}

// LoggedIn は、ログイン中の画面かどうか。
func (p *Page) LoggedIn() bool {
	return strings.Contains(text(p.Doc.Find("header")), "ログアウト")
}

// Total は、「計 N 件」の N。
func (p *Page) Total() int {
	p.t.Helper()
	m := regexp.MustCompile(`計(\d+)件`).FindStringSubmatch(p.Text())
	if m == nil {
		p.t.Fatalf("%s に件数がない: %.300s", p.Path, p.Text())
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// Card は、一覧に並ぶブックマーク 1 件。
type Card struct {
	Path, Title, URL, User, Time string
	Tags                         []string
	Comments                     string
}

// Cards は、一覧のブックマークを上から順に返す。
func (p *Page) Cards() []Card {
	return collect(p.Doc.Find("article.card"), func(s *goquery.Selection) Card {
		path, _ := s.Find(".card-title a").Attr("href")
		return Card{
			Path:     path,
			Title:    text(s.Find(".card-title")),
			URL:      s.Find(".card-subtitle a").AttrOr("href", ""),
			User:     text(s.Find(".card-footer span")),
			Time:     text(s.Find(".card-footer time")),
			Tags:     texts(s.Find(".badge")),
			Comments: regexp.MustCompile(`コメント: \d+件`).FindString(text(s)),
		}
	})
}

// Titles は、一覧のタイトルを上から順に返す。
func (p *Page) Titles() []string {
	var titles []string
	for _, c := range p.Cards() {
		titles = append(titles, c.Title)
	}
	return titles
}

// Tags は、ページに出ているタグの名前を返す。
func (p *Page) Tags() []string { return texts(p.Doc.Find(".badge")) }

func texts(s *goquery.Selection) []string {
	return s.Map(func(_ int, s *goquery.Selection) string { return text(s) })
}

// Comment は、本文が body のコメントの部分だけを返す。
func (p *Page) Comment(body string) *goquery.Selection {
	return p.Doc.Find("article.list-group-item").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return text(s.Find("dd")) == body
	})
}

// CanPress は、ページに text と書かれたリンクかボタンがあるかどうか。
func (p *Page) CanPress(label string) bool { return pressable(p.Doc.Selection, label).Length() > 0 }

// Press は、text と書かれたリンクかボタンを押す。
func (p *Page) Press(label string) *Page {
	p.t.Helper()
	return p.PressIn(p.Doc.Selection, label)
}

// PressIn は、ページの一部の中で、label と書かれたリンクかボタンを押す。
func (p *Page) PressIn(scope *goquery.Selection, label string) *Page {
	p.t.Helper()
	target := pressable(scope, label).First()
	if target.Length() == 0 {
		p.t.Fatalf("%s に %q のリンクもボタンもない", p.Path, label)
	}
	if !target.Is("a") {
		return p.form(target.Closest("form")).submit(target)
	}

	to := p.url(target.AttrOr("href", ""))
	// Rails 版の「削除」や「ログアウト」。Turbo が DELETE に変えて送る
	if method, ok := target.Attr("data-turbo-method"); ok {
		token := p.Doc.Find(`meta[name="csrf-token"]`).AttrOr("content", "")
		return p.request(http.MethodPost, to, url.Values{"_method": {method}}, token)
	}
	return p.request(http.MethodGet, to, nil, "")
}

func pressable(scope *goquery.Selection, label string) *goquery.Selection {
	return scope.Find("a, button, input[type=submit]").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return text(s) == label || s.AttrOr("value", "") == label
	})
}

func (p *Page) url(href string) *url.URL {
	return mustParse(p.t, baseURL).JoinPath(p.Path).ResolveReference(mustParse(p.t, href))
}

// Form は、入力中のフォーム。
//
// 項目は、Rails の user[name] も Go の name も同じ "name" として扱う。
type Form struct {
	page   *Page
	el     *goquery.Selection
	fields []field
}

type field struct {
	name, value string
	el          *goquery.Selection
	on          bool
}

// Form は、name という項目のあるフォームを返す。
func (p *Page) Form(name string) *Form {
	p.t.Helper()
	form := p.Doc.Find("form").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return slices.ContainsFunc(p.form(s).fields, func(f field) bool { return f.is(name) })
	})
	if form.Length() == 0 {
		p.t.Fatalf("%s に %q のあるフォームがない: %.300s", p.Path, name, p.Text())
	}
	return p.form(form.First())
}

func (p *Page) form(el *goquery.Selection) *Form {
	f := &Form{page: p, el: el}
	el.Find("input[name], textarea[name]").Each(func(_ int, s *goquery.Selection) {
		kind := s.AttrOr("type", "text")
		if kind == "submit" {
			return
		}
		value := s.AttrOr("value", "")
		if s.Is("textarea") {
			value = s.Text()
		}
		_, checked := s.Attr("checked")
		if kind == "checkbox" && value == "" {
			value = "on"
		}
		f.fields = append(f.fields, field{name: s.AttrOr("name", ""), value: value, el: s, on: kind != "checkbox" || checked})
	})
	return f
}

var lastName = regexp.MustCompile(`([^\[\]]+)\]?(\[\])?$`)

func (f field) is(name string) bool {
	m := lastName.FindStringSubmatch(f.name)
	return m != nil && m[1] == name && f.el.AttrOr("type", "") != "hidden"
}

// Set は、項目に入力する。
func (f *Form) Set(name, value string) *Form {
	f.page.t.Helper()
	for i := range f.fields {
		if f.fields[i].is(name) {
			f.fields[i].value = value
			return f
		}
	}
	f.page.t.Fatalf("%s のフォームに %q がない", f.page.Path, name)
	return nil
}

// Value は、項目に入っている値を返す。
func (f *Form) Value(name string) string {
	for _, field := range f.fields {
		if field.is(name) {
			return field.value
		}
	}
	return ""
}

// Checked は、label の付いたチェックボックスが on かどうかを返す。
func (f *Form) Checked(label string) bool {
	return slices.ContainsFunc(f.fields, func(field field) bool {
		return field.el.AttrOr("type", "") == "checkbox" && f.label(field.el) == label && field.on
	})
}

// Check は、label の付いたチェックボックスを on にする。
func (f *Form) Check(label string) *Form { f.page.t.Helper(); return f.toggle(label, true) }

// Uncheck は、label の付いたチェックボックスを外す。
func (f *Form) Uncheck(label string) *Form { f.page.t.Helper(); return f.toggle(label, false) }

func (f *Form) toggle(label string, on bool) *Form {
	f.page.t.Helper()
	for i := range f.fields {
		if f.fields[i].el.AttrOr("type", "") == "checkbox" && f.label(f.fields[i].el) == label {
			f.fields[i].on = on
			return f
		}
	}
	f.page.t.Fatalf("%s に %q のチェックボックスがない", f.page.Path, label)
	return nil
}

func (f *Form) label(input *goquery.Selection) string {
	if wrap := input.Closest("label"); wrap.Length() > 0 {
		return text(wrap)
	}
	id := input.AttrOr("id", "")
	return text(f.el.Find("label").FilterFunction(func(_ int, s *goquery.Selection) bool { return id != "" && s.AttrOr("for", "") == id }))
}

// Submit は、フォームを送信する。
func (f *Form) Submit() *Page {
	f.page.t.Helper()
	return f.submit(f.el.Find("button, input[type=submit]").First())
}

func (f *Form) submit(button *goquery.Selection) *Page {
	f.page.t.Helper()
	values := url.Values{}
	for _, field := range f.fields {
		if !field.on {
			continue
		}
		if field.el.Is("textarea") { // 改行はブラウザと同じく CRLF で送る
			field.value = strings.ReplaceAll(field.value, "\n", "\r\n")
		}
		values.Add(field.name, field.value)
	}
	if name := button.AttrOr("name", ""); name != "" {
		values.Add(name, button.AttrOr("value", ""))
	}
	return f.page.request(strings.ToUpper(f.el.AttrOr("method", "get")), f.page.url(f.el.AttrOr("action", "")), values, "")
}

func collect[T any](s *goquery.Selection, f func(*goquery.Selection) T) []T {
	var out []T
	s.Each(func(_ int, s *goquery.Selection) { out = append(out, f(s)) })
	return out
}
