// Package contributions は、日ごとの投稿数を並べた「投稿アクティビティ」のグラフを作る。
package contributions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/views"
)

const weeks = 53

// Day はグラフの 1 マス。Date がゼロ値なら、週の端を埋める空のマス。
type Day struct {
	Date  time.Time
	Count int
}

// Level は、投稿数に応じた色の濃さ（0〜4）。
func (d Day) Level() int {
	switch {
	case d.Count == 0:
		return 0
	case d.Count <= 2:
		return 1
	case d.Count <= 5:
		return 2
	case d.Count <= 10:
		return 3
	default:
		return 4
	}
}

// Recent は、今日までの 53 週分のグラフを、サイト全体の投稿から作る。
func Recent(ctx context.Context) ([][]Day, error) {
	today := startOfDay(date.Now(ctx).In(views.JST))

	rows, err := db.Select[struct {
		Day   string
		Count int
	}](ctx, `
		select to_char(created_at at time zone 'UTC' at time zone 'Asia/Tokyo', 'YYYY-MM-DD') as day, count(*) as count
		from bookmarks where created_at >= ? group by day`, firstDay(today))
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.Day] = row.Count
	}
	return build(today, counts), nil
}

func firstDay(today time.Time) time.Time { return today.AddDate(0, 0, -7*weeks) }

// build は、日曜始まりの週ごとに日を並べる。counts のキーは日本時間の YYYY-MM-DD。
func build(today time.Time, counts map[string]int) [][]Day {
	first := firstDay(today)
	days := make([]Day, int(first.Weekday()), 7*(weeks+2))
	for d := first; !d.After(today); d = d.AddDate(0, 0, 1) {
		days = append(days, Day{Date: d, Count: counts[d.Format(time.DateOnly)]})
	}
	for len(days)%7 != 0 {
		days = append(days, Day{})
	}

	var graph [][]Day
	for ; len(days) > 0; days = days[7:] {
		graph = append(graph, days[:7])
	}
	return graph
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
