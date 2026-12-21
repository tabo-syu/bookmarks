package contributions

import (
	"testing"
	"time"

	"app/views"
)

func Testグラフは日曜始まりで今日までの53週分を並べる(t *testing.T) {
	today := time.Date(2026, 12, 22, 0, 0, 0, 0, views.JST) // 火曜日

	graph := build(today, map[string]int{"2026-12-22": 3, "2025-12-16": 1, "2025-12-15": 9})

	var days []Day
	for i, week := range graph {
		if len(week) != 7 {
			t.Fatalf("%d 週目が %d 日", i, len(week))
		}
		for weekday, day := range week {
			if day.Date.IsZero() {
				continue
			}
			if int(day.Date.Weekday()) != weekday {
				t.Errorf("%s が %d 番目にある", day.Date, weekday)
			}
			days = append(days, day)
		}
	}
	if len(days) != 53*7+1 {
		t.Errorf("%d 日分ある（期待: %d）", len(days), 53*7+1)
	}
	if first := days[0]; first.Date.Format(time.DateOnly) != "2025-12-16" || first.Count != 1 {
		t.Errorf("最初の日が %+v", first)
	}
	if last := days[len(days)-1]; !last.Date.Equal(today) || last.Count != 3 {
		t.Errorf("最後の日が %+v", last)
	}
}

func Test投稿が多い日ほど色が濃い(t *testing.T) {
	for count, want := range map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 5: 2, 6: 3, 10: 3, 11: 4, 100: 4} {
		if got := (Day{Count: count}).Level(); got != want {
			t.Errorf("%d 件のとき %d（期待: %d）", count, got, want)
		}
	}
}
