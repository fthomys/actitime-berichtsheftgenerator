package report

import (
	"fmt"
	"time"

	"berichtsheft-generator/internal/actitime"
)

type Saldo struct {
	Ist  int
	Soll int
}

func (s Saldo) Balance() int      { return s.Ist - s.Soll }
func (s Saldo) IstHM() string     { return formatTime(s.Ist) }
func (s Saldo) SollHM() string    { return formatTime(s.Soll) }
func (s Saldo) BalanceHM() string { return signedHM(s.Balance()) }

func SumSaldo(timetracks []actitime.TimetrackDay, leave *actitime.Leavetime, schedule []int) Saldo {
	ist := 0
	for _, tt := range timetracks {
		for _, rec := range tt.Records {
			ist += rec.Time
		}
	}
	if leave != nil {
		for _, lv := range leave.Entries {
			ist += lv.LeaveTime
		}
	}
	soll := 0
	for _, m := range schedule {
		soll += m
	}
	return Saldo{Ist: ist, Soll: soll}
}

func signedHM(minutes int) string {
	sign := "+"
	if minutes < 0 {
		sign = "-"
		minutes = -minutes
	}
	return fmt.Sprintf("%s%02d:%02d", sign, minutes/60, minutes%60)
}

func Ausbildungsjahr(ausbildungsbeginn string, target time.Time) (int, error) {
	start, err := parseDate(ausbildungsbeginn)
	if err != nil {
		return 0, fmt.Errorf("Ausbildungsbeginn: %w", err)
	}
	return yearOfApprenticeship(start, target), nil
}

func AusbildungsjahrStart(ausbildungsbeginn string, target time.Time) (time.Time, error) {
	start, err := parseDate(ausbildungsbeginn)
	if err != nil {
		return time.Time{}, fmt.Errorf("Ausbildungsbeginn: %w", err)
	}
	n := yearOfApprenticeship(start, target)
	if n < 1 {
		n = 1
	}
	return start.AddDate(n-1, 0, 0), nil
}
