package report

import (
	"testing"

	"berichtsheft-generator/internal/actitime"
)

func TestSumSaldo(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("Mon")}, {Time: 30, Comment: sp("extra")}}},
		{Date: "2026-06-09", Records: []actitime.Record{{Time: 450, Comment: sp("Tue")}}},
	}
	leave := &actitime.Leavetime{
		Entries: []actitime.LeavetimeEntry{{Date: "2026-06-10", LeaveTime: 480, LeaveTypeID: 1}},
		Types:   map[int]string{1: "Urlaub"},
	}
	schedule := []int{480, 480, 480, 480, 480}

	s := SumSaldo(tts, leave, schedule)
	if s.Ist != 1440 {
		t.Errorf("Ist = %d, want 1440", s.Ist)
	}
	if s.Soll != 2400 {
		t.Errorf("Soll = %d, want 2400", s.Soll)
	}
	if s.Balance() != -960 {
		t.Errorf("Balance = %d, want -960", s.Balance())
	}
	if s.BalanceHM() != "-16:00" {
		t.Errorf("BalanceHM = %q, want -16:00", s.BalanceHM())
	}
}

func TestSumSaldoPositiveAndNilLeave(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 510, Comment: sp("Mon")}}},
	}
	s := SumSaldo(tts, nil, []int{480})
	if s.Balance() != 30 || s.BalanceHM() != "+00:30" {
		t.Errorf("Balance = %d (%s), want 30 (+00:30)", s.Balance(), s.BalanceHM())
	}
}

func TestAusbildungsjahr(t *testing.T) {
	cases := []struct {
		target string
		want   int
	}{
		{"2024-09-01", 1},
		{"2025-06-12", 1},
		{"2025-09-05", 2},
		{"2026-06-12", 2},
	}
	for _, c := range cases {
		got, err := Ausbildungsjahr("2024-09-01", mustDate(t, c.target))
		if err != nil {
			t.Fatalf("Ausbildungsjahr(%s): %v", c.target, err)
		}
		if got != c.want {
			t.Errorf("Ausbildungsjahr(2024-09-01, %s) = %d, want %d", c.target, got, c.want)
		}
	}
}

func TestAusbildungsjahrStart(t *testing.T) {
	cases := []struct {
		target string
		want   string
	}{
		{"2024-10-01", "2024-09-01"},
		{"2025-06-12", "2024-09-01"},
		{"2026-06-12", "2025-09-01"},
		{"2026-09-05", "2026-09-01"},
	}
	for _, c := range cases {
		got, err := AusbildungsjahrStart("2024-09-01", mustDate(t, c.target))
		if err != nil {
			t.Fatalf("AusbildungsjahrStart(%s): %v", c.target, err)
		}
		if formatYMD(got) != c.want {
			t.Errorf("AusbildungsjahrStart(2024-09-01, %s) = %s, want %s", c.target, formatYMD(got), c.want)
		}
	}
}
