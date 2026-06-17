package main

import (
	"strings"
	"testing"

	"berichtsheft-generator/internal/report"
)

func TestBuildBodyWithSaldos(t *testing.T) {
	sum := &saldoSummary{
		Ausbildungsjahr:      2,
		Week:                 report.Saldo{Ist: 2550, Soll: 2400},
		Month:                report.Saldo{Ist: 9000, Soll: 9600},
		Year:                 report.Saldo{Ist: 48000, Soll: 48000},
		AusbildungsjahrSaldo: report.Saldo{Ist: 60000, Soll: 60450},
	}
	body := buildBody("08.06.2026", "12.06.2026", []string{"Fehlender Kommentar am 09.06.2026"}, sum)

	for _, want := range []string{
		"Anbei das Berichtsheft für den Zeitraum 08.06.2026 bis 12.06.2026.",
		"Ausbildungsjahr: 2",
		"Wochensaldo: +02:30 (Ist 42:30 / Soll 40:00)",
		"Monatssaldo: -10:00 (Ist 150:00 / Soll 160:00)",
		"Jahressaldo: +00:00 (Ist 800:00 / Soll 800:00)",
		"Ausbildungsjahressaldo: -07:30 (Ist 1000:00 / Soll 1007:30)",
		"Hinweise:",
		"Fehlender Kommentar am 09.06.2026",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q\n---\n%s", want, body)
		}
	}
}

func TestBuildBodyWithoutSaldos(t *testing.T) {
	body := buildBody("08.06.2026", "12.06.2026", nil, nil)
	if strings.Contains(body, "saldo") || strings.Contains(body, "Ausbildungsjahr") {
		t.Errorf("body should have no saldo section when summary is nil: %q", body)
	}
}
