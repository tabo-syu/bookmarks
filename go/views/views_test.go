package views

import (
	"slices"
	"strings"
	"testing"
)

func Testページ送りは今のページの前後4ページを出す(t *testing.T) {
	for _, c := range []struct {
		current, last int
		want          []int
	}{
		{1, 3, []int{1, 2, 3}},
		{1, 25, []int{1, 2, 3, 4, 5, 0}},
		{6, 25, []int{0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 0}},
		{7, 25, []int{0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 0}},
		{20, 25, []int{0, 16, 17, 18, 19, 20, 21, 22, 23, 24, 0}},
		{25, 25, []int{0, 21, 22, 23, 24, 25}},
	} {
		if got := pages(c.current, c.last); !slices.Equal(got, c.want) {
			t.Errorf("%d / %d ページで %v（期待: %v）", c.current, c.last, got, c.want)
		}
	}
}

func Test長い文章は省略記号を含めて指定の文字数に縮める(t *testing.T) {
	exact := strings.Repeat("あ", 75)
	if got := truncate(exact, 75); got != exact {
		t.Errorf("ちょうどの長さなのに縮めた: %q", got)
	}
	if got, want := truncate(exact+"い", 75), strings.Repeat("あ", 72)+"..."; got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
}
