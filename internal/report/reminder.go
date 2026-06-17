package report

import "time"

type DayStatus struct {
	Weekday      string
	Date         string
	Minutes      int
	Time         string
	Expected     int
	ExpectedTime string
}

func IncompleteDays(rep *Report, weekFrom string, schedule []int, now time.Time) ([]DayStatus, error) {
	monday, err := parseDate(weekFrom)
	if err != nil {
		return nil, err
	}

	byDate := map[string]int{}
	for _, w := range rep.Weeks {
		for _, d := range w.Days {
			byDate[d.Date] = d.Minutes
		}
	}

	nowYMD := now.Format(dateLayout)

	var out []DayStatus
	for i := 0; i < 5 && i < len(schedule); i++ {
		day := monday.AddDate(0, 0, i)
		if formatYMD(day) > nowYMD {
			break
		}
		expected := schedule[i]
		if expected <= 0 {
			continue
		}
		mins := byDate[formatGerman(day)]
		if mins < expected {
			out = append(out, DayStatus{
				Weekday:      germanWeekday(day),
				Date:         formatGerman(day),
				Minutes:      mins,
				Time:         formatTime(mins),
				Expected:     expected,
				ExpectedTime: formatTime(expected),
			})
		}
	}
	return out, nil
}

func IncompleteToday(rep *Report, schedule []int, now time.Time, minMinutes int) *DayStatus {
	idx := weekdayValue(now)
	if idx > 4 || idx >= len(schedule) {
		return nil
	}
	expected := schedule[idx]
	if expected <= 0 {
		return nil
	}

	floor := minMinutes
	if floor <= 0 {
		floor = 1
	}
	if floor > expected {
		floor = expected
	}

	today := formatGerman(now)
	mins := 0
	for _, w := range rep.Weeks {
		for _, d := range w.Days {
			if d.Date == today {
				mins = d.Minutes
			}
		}
	}
	if mins >= floor {
		return nil
	}

	return &DayStatus{
		Weekday:      germanWeekday(now),
		Date:         today,
		Minutes:      mins,
		Time:         formatTime(mins),
		Expected:     expected,
		ExpectedTime: formatTime(expected),
	}
}
