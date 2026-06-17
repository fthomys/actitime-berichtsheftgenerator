package report

import (
	"testing"
	"time"
)

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := parseDate(s)
	if err != nil {
		t.Fatalf("parseDate(%q): %v", s, err)
	}
	return d
}

func TestReportNumber(t *testing.T) {
	start := "2022-09-01"
	cases := []struct {
		target string
		want   int
	}{
		{"2022-09-05", 2},
		{"2022-09-12", 3},
		{"2022-09-04", 1},
	}
	for _, c := range cases {
		got := reportNumber(mustDate(t, start), mustDate(t, c.target))
		if got != c.want {
			t.Errorf("reportNumber(%s, %s) = %d, want %d", start, c.target, got, c.want)
		}
	}
}

func TestYearOfApprenticeship(t *testing.T) {
	start := "2022-09-01"
	cases := []struct {
		target string
		want   int
	}{
		{"2022-09-01", 1},
		{"2022-09-05", 1},
		{"2023-09-05", 2},
		{"2024-09-05", 3},
	}
	for _, c := range cases {
		got := yearOfApprenticeship(mustDate(t, start), mustDate(t, c.target))
		if got != c.want {
			t.Errorf("yearOfApprenticeship(%s, %s) = %d, want %d", start, c.target, got, c.want)
		}
	}
}

func TestDefaultWeekRange(t *testing.T) {
	cases := []struct {
		name     string
		now      string
		wantFrom string
		wantTo   string
	}{
		{"sunday", "2026-06-14", "2026-06-08", "2026-06-12"},
		{"tuesday", "2026-06-16", "2026-06-08", "2026-06-12"},
		{"friday", "2026-06-12", "2026-06-08", "2026-06-12"},
		{"monday", "2026-06-15", "2026-06-08", "2026-06-12"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from, to := DefaultWeekRange(mustDate(t, c.now))
			if from != c.wantFrom || to != c.wantTo {
				t.Errorf("DefaultWeekRange(%s) = %s..%s, want %s..%s", c.now, from, to, c.wantFrom, c.wantTo)
			}
		})
	}
}

func TestAllWeekRanges(t *testing.T) {
	now := mustDate(t, "2026-06-16")
	ranges, err := AllWeekRanges("2026-05-18", now)
	if err != nil {
		t.Fatalf("AllWeekRanges: %v", err)
	}
	want := [][2]string{
		{"2026-05-18", "2026-05-22"},
		{"2026-05-25", "2026-05-29"},
		{"2026-06-01", "2026-06-05"},
		{"2026-06-08", "2026-06-12"},
	}
	if len(ranges) != len(want) {
		t.Fatalf("got %d ranges, want %d: %v", len(ranges), len(want), ranges)
	}
	for i, w := range want {
		if ranges[i] != w {
			t.Errorf("range[%d] = %v, want %v", i, ranges[i], w)
		}
	}

	mid, err := AllWeekRanges("2026-05-20", now)
	if err != nil {
		t.Fatalf("AllWeekRanges mid-week start: %v", err)
	}
	if mid[0] != ([2]string{"2026-05-18", "2026-05-22"}) {
		t.Errorf("mid-week start should snap to Monday, got %v", mid[0])
	}
}

func TestWeekRangeForDate(t *testing.T) {
	cases := []struct {
		name     string
		date     string
		wantFrom string
		wantTo   string
	}{
		{"monday", "2026-06-08", "2026-06-08", "2026-06-12"},
		{"wednesday", "2026-06-10", "2026-06-08", "2026-06-12"},
		{"friday", "2026-06-12", "2026-06-08", "2026-06-12"},
		{"saturday", "2026-06-13", "2026-06-08", "2026-06-12"},
		{"sunday", "2026-06-14", "2026-06-08", "2026-06-12"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from, to := WeekRangeForDate(mustDate(t, c.date))
			if from != c.wantFrom || to != c.wantTo {
				t.Errorf("WeekRangeForDate(%s) = %s..%s, want %s..%s", c.date, from, to, c.wantFrom, c.wantTo)
			}
		})
	}
}

func TestFormatTime(t *testing.T) {
	cases := map[int]string{
		0:   "00:00",
		5:   "00:05",
		60:  "01:00",
		480: "08:00",
		495: "08:15",
	}
	for min, want := range cases {
		if got := formatTime(min); got != want {
			t.Errorf("formatTime(%d) = %q, want %q", min, got, want)
		}
	}
}

func TestWeekdayValue(t *testing.T) {
	cases := map[string]int{
		"2026-06-08": 0,
		"2026-06-12": 4,
		"2026-06-14": 6,
	}
	for s, want := range cases {
		if got := weekdayValue(mustDate(t, s)); got != want {
			t.Errorf("weekdayValue(%s) = %d, want %d", s, got, want)
		}
	}
}
