package report

import (
	"strings"
	"testing"

	"berichtsheft-generator/internal/actitime"
)

func sp(s string) *string { return &s }

func TestBuildTimetrackAggregation(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{
			{Time: 240, Comment: sp("Task A")},
			{Time: 240, Comment: sp("Task B")},
		}},
		{Date: "2026-06-12", Records: []actitime.Record{
			{Time: 480, Comment: sp("Friday work")},
		}},
	}

	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(rep.Weeks) != 1 {
		t.Fatalf("got %d weeks, want 1", len(rep.Weeks))
	}
	w := rep.Weeks[0]
	if len(w.Days) != 2 {
		t.Fatalf("got %d days, want 2", len(w.Days))
	}

	mon := w.Days[0]
	if mon.Weekday != "Montag" || mon.Date != "08.06.2026" {
		t.Errorf("Monday header wrong: %s %s", mon.Weekday, mon.Date)
	}
	if mon.Minutes != 480 || mon.Time != "08:00" {
		t.Errorf("Monday time wrong: %d %s", mon.Minutes, mon.Time)
	}
	if string(mon.Comment) != "Task A<br />Task B" {
		t.Errorf("Monday comment = %q", mon.Comment)
	}

	fri := w.Days[1]
	if fri.Weekday != "Freitag" {
		t.Errorf("expected Freitag, got %s", fri.Weekday)
	}

	if w.FirstDate != "08.06.2026" || w.LastDate != "12.06.2026" {
		t.Errorf("week range = %s..%s", w.FirstDate, w.LastDate)
	}
	if w.TwoPage {
		t.Errorf("did not expect two-page report")
	}
}

func TestBuildWeeklyTotal(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("Mon")}}},
		{Date: "2026-06-09", Records: []actitime.Record{{Time: 450, Comment: sp("Tue")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := rep.Weeks[0].Total; got != "15:30" {
		t.Errorf("Total = %q, want 15:30", got)
	}
}

func TestBuildLeaveMergeAndCreate(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{
			{Time: 480, Comment: sp("Monday work")},
		}},
	}
	leave := &actitime.Leavetime{
		Entries: []actitime.LeavetimeEntry{
			{Date: "2026-06-08", LeaveTime: 120, LeaveTypeID: 1},
			{Date: "2026-06-09", LeaveTime: 480, LeaveTypeID: 1},
		},
		Types: map[int]string{1: "Urlaub"},
	}

	rep, err := Build(tts, leave, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	w := rep.Weeks[0]
	if len(w.Days) != 2 {
		t.Fatalf("got %d days, want 2", len(w.Days))
	}

	mon := w.Days[0]
	if mon.Minutes != 600 || mon.Time != "10:00" {
		t.Errorf("merged Monday wrong: %d %s", mon.Minutes, mon.Time)
	}
	if string(mon.Comment) != "Monday work<br />Urlaub" {
		t.Errorf("merged Monday comment = %q", mon.Comment)
	}

	tue := w.Days[1]
	if tue.Weekday != "Dienstag" || tue.Time != "08:00" || string(tue.Comment) != "Urlaub" {
		t.Errorf("leave-only Tuesday wrong: %s %s %q", tue.Weekday, tue.Time, tue.Comment)
	}
}

func TestBuildTwoPageOverflow(t *testing.T) {
	lines := make([]string, 18)
	for i := range lines {
		lines[i] = "line"
	}
	bigComment := strings.Join(lines, "\n")

	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{
			{Time: 480, Comment: sp(bigComment)},
		}},
	}

	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !rep.Weeks[0].TwoPage {
		t.Errorf("expected two-page report for overflowing comment")
	}
}

func TestBuildMissingCommentWarns(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{
			{Time: 480, Comment: nil},
		}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(rep.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(rep.Warnings), rep.Warnings)
	}
	if rep.Weeks[0].Days[0].Minutes != 480 {
		t.Errorf("expected minutes counted despite missing comment")
	}
}
