package report

import (
	"fmt"
	"html"
	"html/template"
	"log/slog"
	"sort"
	"strings"
	"time"

	"berichtsheft-generator/internal/actitime"
)

const brTag = "<br />"

type Day struct {
	date         time.Time
	weekdayValue int

	Weekday string
	Date    string
	Minutes int
	Time    string
	Comment template.HTML
}

type Week struct {
	Days                 []Day
	FirstDate            string
	LastDate             string
	YearOfApprenticeship int
	ReportNumber         int
	TwoPage              bool
	Total                string
}

type Report struct {
	Weeks     []Week
	Warnings  []string
	ShowTotal bool
}

type weekBucket struct {
	key  string
	days map[int]*Day
}

func Build(timetracks []actitime.TimetrackDay, leave *actitime.Leavetime, ausbildungsbeginn string) (*Report, error) {
	start, err := parseDate(ausbildungsbeginn)
	if err != nil {
		return nil, fmt.Errorf("Ausbildungsbeginn: %w", err)
	}

	rep := &Report{}
	buckets := map[string]*weekBucket{}

	getDay := func(date time.Time) (*Day, *weekBucket) {
		isoYear, isoWeek := date.ISOWeek()
		key := fmt.Sprintf("%04d-%02d", isoYear, isoWeek)
		b := buckets[key]
		if b == nil {
			b = &weekBucket{key: key, days: map[int]*Day{}}
			buckets[key] = b
		}
		wv := weekdayValue(date)
		d := b.days[wv]
		if d == nil {
			d = &Day{
				date:         date,
				weekdayValue: wv,
				Weekday:      germanWeekday(date),
				Date:         formatGerman(date),
			}
			b.days[wv] = d
		}
		return d, b
	}

	for _, tt := range timetracks {
		date, err := parseDate(tt.Date)
		if err != nil {
			return nil, err
		}
		day, _ := getDay(date)

		var parts []string
		if existing := string(day.Comment); existing != "" {
			parts = append(parts, existing)
		}
		for _, rec := range tt.Records {
			day.Minutes += rec.Time
			if rec.Comment == nil || strings.TrimSpace(*rec.Comment) == "" {
				rep.Warnings = append(rep.Warnings, "Fehlender Kommentar am "+formatGerman(date))
				continue
			}
			parts = append(parts, commentToHTML(*rec.Comment))
		}
		day.Comment = template.HTML(strings.Join(parts, brTag))
		day.Time = formatTime(day.Minutes)
	}

	if leave != nil {
		for _, lv := range leave.Entries {
			date, err := parseDate(lv.Date)
			if err != nil {
				return nil, err
			}
			isoYear, isoWeek := date.ISOWeek()
			key := fmt.Sprintf("%04d-%02d", isoYear, isoWeek)
			wv := weekdayValue(date)

			typeName := leave.Types[lv.LeaveTypeID]

			existing := false
			if b := buckets[key]; b != nil {
				if d := b.days[wv]; d != nil {
					existing = true
					d.Minutes += lv.LeaveTime
					d.Time = formatTime(d.Minutes)
					if d.Comment != "" {
						d.Comment += brTag
					}
					d.Comment += template.HTML(html.EscapeString(typeName))
				}
			}
			if !existing {
				day, _ := getDay(date)
				day.Comment = template.HTML(html.EscapeString(typeName))
				day.Time = "08:00"
			}
		}
	}

	for _, b := range buckets {
		days := make([]Day, 0, len(b.days))
		for _, d := range b.days {
			days = append(days, *d)
		}
		sort.Slice(days, func(i, j int) bool {
			return days[i].weekdayValue < days[j].weekdayValue
		})

		first := days[0]
		last := days[len(days)-1]

		overflow := 0
		total := 0
		for _, d := range days {
			total += d.Minutes
			if extra := strings.Count(string(d.Comment), brTag) - 6; extra > 0 {
				overflow += extra
			}
		}

		rep.Weeks = append(rep.Weeks, Week{
			Days:                 days,
			FirstDate:            first.Date,
			LastDate:             last.Date,
			YearOfApprenticeship: yearOfApprenticeship(start, first.date),
			ReportNumber:         reportNumber(start, first.date),
			TwoPage:              overflow > 10,
			Total:                formatTime(total),
		})
	}

	sort.Slice(rep.Weeks, func(i, j int) bool {
		return rep.Weeks[i].Days[0].date.Before(rep.Weeks[j].Days[0].date)
	})

	slog.With("component", "report").Debug("built report",
		"weeks", len(rep.Weeks), "warnings", len(rep.Warnings))

	return rep, nil
}

func commentToHTML(s string) string {
	escaped := html.EscapeString(s)
	escaped = strings.ReplaceAll(escaped, "\r\n", brTag)
	escaped = strings.ReplaceAll(escaped, "\n", brTag)
	return escaped
}

func (r *Report) DateRange() (from, to string) {
	if len(r.Weeks) == 0 {
		return "", ""
	}
	first := r.Weeks[0].Days[0].date
	lastWeek := r.Weeks[len(r.Weeks)-1]
	last := lastWeek.Days[len(lastWeek.Days)-1].date
	return formatYMD(first), formatYMD(last)
}
