package report

import (
	"testing"

	"berichtsheft-generator/internal/actitime"
)

func fullWeek() []int { return []int{480, 480, 480, 480, 480} }

func TestIncompleteDays(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
		{Date: "2026-06-09", Records: []actitime.Record{{Time: 120, Comment: sp("nur 2h")}}},
		{Date: "2026-06-10", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-12")
	days, err := IncompleteDays(rep, "2026-06-08", fullWeek(), now)
	if err != nil {
		t.Fatalf("IncompleteDays: %v", err)
	}

	if len(days) != 3 {
		t.Fatalf("got %d incomplete days, want 3: %+v", len(days), days)
	}
	if days[0].Date != "09.06.2026" || days[0].Minutes != 120 || days[0].Time != "02:00" || days[0].ExpectedTime != "08:00" {
		t.Errorf("Tuesday wrong: %+v", days[0])
	}
	if days[1].Date != "11.06.2026" || days[1].Minutes != 0 {
		t.Errorf("Thursday should be missing: %+v", days[1])
	}
	if days[2].Date != "12.06.2026" || days[2].Minutes != 0 {
		t.Errorf("Friday should be missing: %+v", days[2])
	}
}

func TestIncompleteDaysSkipsHoliday(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-01", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
		{Date: "2026-06-02", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
		{Date: "2026-06-03", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
		{Date: "2026-06-05", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	schedule := []int{480, 480, 480, 0, 480}
	now := mustDate(t, "2026-06-06")
	days, err := IncompleteDays(rep, "2026-06-01", schedule, now)
	if err != nil {
		t.Fatalf("IncompleteDays: %v", err)
	}
	if len(days) != 0 {
		t.Fatalf("Thursday is a nonworking day (schedule 0) and must not be flagged, got %+v", days)
	}
}

func TestIncompleteDaysPartialAgainstSchedule(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-03", Records: []actitime.Record{{Time: 225, Comment: sp("teils")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	schedule := []int{0, 0, 480, 0, 0}
	now := mustDate(t, "2026-06-06")
	days, err := IncompleteDays(rep, "2026-06-01", schedule, now)
	if err != nil {
		t.Fatalf("IncompleteDays: %v", err)
	}
	if len(days) != 1 {
		t.Fatalf("only Wednesday should be flagged, got %+v", days)
	}
	if days[0].Date != "03.06.2026" || days[0].Minutes != 225 || days[0].Time != "03:45" || days[0].ExpectedTime != "08:00" {
		t.Errorf("Wednesday wrong: %+v", days[0])
	}
}

func TestIncompleteDaysSkipsFuture(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-09")
	days, err := IncompleteDays(rep, "2026-06-08", fullWeek(), now)
	if err != nil {
		t.Fatalf("IncompleteDays: %v", err)
	}
	if len(days) != 1 || days[0].Date != "09.06.2026" {
		t.Fatalf("only Tuesday should be flagged, got %+v", days)
	}
}

func TestIncompleteTodayEmptyDefaultFlagsEmptyDay(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-09")
	day := IncompleteToday(rep, fullWeek(), now, 0)
	if day == nil {
		t.Fatal("expected empty today (Tuesday) to be flagged")
	}
	if day.Date != "09.06.2026" || day.Minutes != 0 || day.ExpectedTime != "08:00" {
		t.Errorf("today status wrong: %+v", day)
	}
}

func TestIncompleteTodayEmptyDefaultIgnoresPartial(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 120, Comment: sp("nur 2h, Gleitzeit")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-08")
	if day := IncompleteToday(rep, fullWeek(), now, 0); day != nil {
		t.Fatalf("with empty-only default a partial day (flextime) must not be flagged, got %+v", day)
	}
}

func TestIncompleteTodayBelowMin(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 120, Comment: sp("nur 2h")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-08")
	day := IncompleteToday(rep, fullWeek(), now, 240)
	if day == nil || day.Time != "02:00" || day.ExpectedTime != "08:00" {
		t.Fatalf("expected Monday below 4h min flagged, got %+v", day)
	}
}

func TestIncompleteTodayAboveMin(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 300, Comment: sp("5h, Gleitzeit ok")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-08")
	if day := IncompleteToday(rep, fullWeek(), now, 240); day != nil {
		t.Fatalf("5h is above the 4h min and must not be flagged, got %+v", day)
	}
}

func TestIncompleteTodayMinCappedAtPlanned(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 120, Comment: sp("kurzer Tag voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	schedule := []int{120, 480, 480, 480, 480}
	now := mustDate(t, "2026-06-08")
	if day := IncompleteToday(rep, schedule, now, 240); day != nil {
		t.Fatalf("min must be capped at the day's planned hours, got %+v", day)
	}
}

func TestIncompleteTodayComplete(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-08")
	if day := IncompleteToday(rep, fullWeek(), now, 0); day != nil {
		t.Fatalf("complete day must not be flagged, got %+v", day)
	}
}

func TestIncompleteTodayWeekend(t *testing.T) {
	rep, err := Build(nil, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-13")
	if day := IncompleteToday(rep, fullWeek(), now, 0); day != nil {
		t.Fatalf("Saturday must not be flagged, got %+v", day)
	}
}

func TestIncompleteTodayNonWorkingDay(t *testing.T) {
	rep, err := Build(nil, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	schedule := []int{480, 480, 0, 480, 480}
	now := mustDate(t, "2026-06-10")
	if day := IncompleteToday(rep, schedule, now, 0); day != nil {
		t.Fatalf("non-working Wednesday (schedule 0) must not be flagged, got %+v", day)
	}
}

func TestIncompleteDaysAllComplete(t *testing.T) {
	var tts []actitime.TimetrackDay
	for _, d := range []string{"2026-06-08", "2026-06-09", "2026-06-10", "2026-06-11", "2026-06-12"} {
		tts = append(tts, actitime.TimetrackDay{Date: d, Records: []actitime.Record{{Time: 480, Comment: sp("voll")}}})
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	now := mustDate(t, "2026-06-14")
	days, err := IncompleteDays(rep, "2026-06-08", fullWeek(), now)
	if err != nil {
		t.Fatalf("IncompleteDays: %v", err)
	}
	if len(days) != 0 {
		t.Fatalf("expected no incomplete days, got %+v", days)
	}
}
