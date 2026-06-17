package report

import (
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

const germanLayout = "02.01.2006"

func parseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation(dateLayout, s, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse date %q: %w", s, err)
	}
	return t, nil
}

func formatYMD(t time.Time) string { return t.Format(dateLayout) }

func formatGerman(t time.Time) string { return t.Format(germanLayout) }

func weekdayValue(t time.Time) int {
	return (int(t.Weekday()) + 6) % 7
}

var germanWeekdays = map[time.Weekday]string{
	time.Monday:    "Montag",
	time.Tuesday:   "Dienstag",
	time.Wednesday: "Mittwoch",
	time.Thursday:  "Donnerstag",
	time.Friday:    "Freitag",
	time.Saturday:  "Samstag",
	time.Sunday:    "Sonntag",
}

func germanWeekday(t time.Time) string { return germanWeekdays[t.Weekday()] }

func formatTime(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

func reportNumber(start, target time.Time) int {
	t := start
	for t.Weekday() != time.Sunday {
		t = t.AddDate(0, 0, 1)
	}
	n := 1
	for t.Before(target) {
		t = t.AddDate(0, 0, 7)
		n++
	}
	return n
}

func yearOfApprenticeship(start, target time.Time) int {
	t := start
	year := 0
	for !t.After(target) {
		t = t.AddDate(1, 0, 0)
		year++
	}
	return year
}

func AllWeekRanges(ausbildungsbeginn string, now time.Time) ([][2]string, error) {
	start, err := parseDate(ausbildungsbeginn)
	if err != nil {
		return nil, err
	}
	monday := start.AddDate(0, 0, -weekdayValue(start))

	lastFrom, _ := DefaultWeekRange(now)
	lastMonday, err := parseDate(lastFrom)
	if err != nil {
		return nil, err
	}

	var ranges [][2]string
	for d := monday; !d.After(lastMonday); d = d.AddDate(0, 0, 7) {
		friday := d.AddDate(0, 0, 4)
		ranges = append(ranges, [2]string{formatYMD(d), formatYMD(friday)})
	}
	return ranges, nil
}

func WeekRangeForDate(d time.Time) (from, to string) {
	monday := d.AddDate(0, 0, -weekdayValue(d))
	friday := monday.AddDate(0, 0, 4)
	return formatYMD(monday), formatYMD(friday)
}

func ParseWeekdate(s string) (time.Time, error) {
	return parseDate(s)
}

func DefaultWeekRange(now time.Time) (from, to string) {
	wd := weekdayValue(now)
	var minus int
	switch {
	case wd < 4:
		minus = wd + 3
	case wd > 4:
		minus = wd - 4
	default:
		minus = 0
	}
	friday := now.AddDate(0, 0, -minus)
	monday := now.AddDate(0, 0, -(minus + 4))
	return formatYMD(monday), formatYMD(friday)
}
