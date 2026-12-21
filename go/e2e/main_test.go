//go:build e2e

// Package e2e は、動いているアプリを外から HTTP で操作するテスト。
//
// Rails 版と Go 版の両方に同じものを流し、移行しても動きが変わらないことを確かめる。
// アプリの中身や DB には触れず、画面に出るものと Discord への通知だけを見る。
package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var (
	baseURL = os.Getenv("E2E_BASE_URL")

	// onRails は、移行で意図して変える動きの期待値を分けるときだけ使う。
	onRails = os.Getenv("E2E_TARGET") == "rails"
)

func TestMain(m *testing.M) {
	mux := http.NewServeMux()
	mux.Handle("site.example/", site)
	mux.Handle("intranet.example/", intranet)
	mux.Handle("discord.example/", discord)
	// IP アドレスを直接指定したアクセスも、LAN 内のサーバーへのアクセスとして数える
	mux.Handle("/", intranet)

	go func() {
		if err := http.ListenAndServe(":80", mux); err != nil {
			fmt.Fprintln(os.Stderr, "偽サーバーを起動できない:", err)
			os.Exit(1)
		}
	}()

	os.Exit(m.Run())
}

// site は、ブックマークされる側の公開 Web サイト。
var site = &fakeSite{pages: map[string]http.HandlerFunc{}}

type fakeSite struct {
	mu    sync.Mutex
	pages map[string]http.HandlerFunc
}

func (s *fakeSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	page, ok := s.pages[r.URL.Path]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	page(w, r)
}

func (s *fakeSite) add(page http.HandlerFunc) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := fmt.Sprintf("/pages/%d", len(s.pages)+1)
	s.pages[path] = page
	return "http://site.example" + path
}

// HTML は、中身が html のページを作って URL を返す。
func (s *fakeSite) HTML(html string) string {
	return s.add(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
	})
}

// Titled は、タイトルだけのページを作って URL を返す。
func (s *fakeSite) Titled(title string) string {
	return s.HTML("<!DOCTYPE html><html><head><title>" + title + "</title></head><body></body></html>")
}

// Redirect は、to へ転送するページを作って URL を返す。
func (s *fakeSite) Redirect(to string) string {
	return s.add(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, to, http.StatusFound)
	})
}

// intranet は、外から読まれてはいけない LAN 内のサーバー。
var intranet = &fakeIntranet{}

type fakeIntranet struct {
	mu   sync.Mutex
	hits int
}

func (i *fakeIntranet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	i.mu.Lock()
	i.hits++
	i.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<title>社外秘</title>")
}

func (i *fakeIntranet) Hits() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.hits
}

// discord は、通知の送り先になる偽の Discord API。
var discord = &fakeDiscord{messages: make(chan string, 100)}

type fakeDiscord struct {
	messages chan string
	down     atomic.Bool // true の間は、障害中としてエラーを返す
}

func (d *fakeDiscord) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	if d.down.Load() {
		http.Error(w, "障害中", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/api/v10/channels/1234/messages" {
		http.Error(w, "想定外のリクエスト: "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	d.messages <- strings.TrimSpace(body.Content)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"id":"1"}`)
}

// Expect は、次の通知の中身が want であることを確かめる。
func (d *fakeDiscord) Expect(t *testing.T, want string) {
	t.Helper()
	select {
	case got := <-d.messages:
		if got != want {
			t.Errorf("Discord への通知\n got: %q\nwant: %q", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Errorf("Discord に通知が来ない（期待: %q）", want)
	}
}

// ExpectNone は、読まれていない通知が残っていないことを確かめる。
func (d *fakeDiscord) ExpectNone(t *testing.T) {
	t.Helper()
	for {
		select {
		case got := <-d.messages:
			t.Errorf("余計な通知が来た: %q", got)
		default:
			return
		}
	}
}

func mustParse(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
