// Package views は、テンプレートから呼ぶ関数を定義する。
package views

import (
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// JST は、画面に出す日時のタイムゾーン。
var JST = time.FixedZone("JST", 9*60*60)

// Funcs は、リクエストによらない関数を返す。
func Funcs() template.FuncMap {
	return template.FuncMap{
		"asset":    asset,
		"datetime": func(t time.Time) string { return t.In(JST).Format("2006/01/02 15:04") },
		"iso8601":  func(t time.Time) string { return t.In(JST).Format(time.RFC3339) },
		"pages":    pages,
		"truncate": truncate,
	}
}

// asset は、public/ のファイルの URL を返す。中身が変わると URL も変わるので、古いキャッシュが使われない。
func asset(name string) (string, error) {
	hash, err := hashes(name)
	return "/" + name + "?v=" + hash, err
}

var hashes = func() func(string) (string, error) {
	var cache sync.Map
	return func(name string) (string, error) {
		if hash, ok := cache.Load(name); ok {
			return hash.(string), nil
		}
		content, err := os.ReadFile(filepath.Join("public", name))
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(content)
		hash := hex.EncodeToString(sum[:6])
		cache.Store(name, hash)
		return hash, nil
	}
}()

// truncate は、max 文字を超える文章を、"..." を含めて max 文字に縮める。
func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
}

// pages は、ページ送りに並べるページ番号を返す。0 は省略記号を表す。
//
// 今のページの前後 4 ページを出し、その外側は省略する。
func pages(current, last int) []int {
	const window = 4
	from, to := max(1, current-window), min(last, current+window)

	var numbers []int
	if from > 1 {
		numbers = append(numbers, 0)
	}
	for n := from; n <= to; n++ {
		numbers = append(numbers, n)
	}
	if to < last {
		numbers = append(numbers, 0)
	}
	return numbers
}
