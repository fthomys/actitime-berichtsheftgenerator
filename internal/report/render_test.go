package report

import (
	"strings"
	"testing"

	"berichtsheft-generator/internal/actitime"
)

func TestRenderHTML(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("Task A")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	user := &actitime.User{FullName: "Max Mustermann", Department: "Professional Services"}
	html, err := RenderHTML(rep, user)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}

	for _, want := range []string{
		"Ausbildungsnachweis",
		"Max Mustermann",
		"Professional Services",
		"Task A",
		"data:image/png;base64,",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	if strings.Contains(html, "ZgotmplZ") {
		t.Errorf("logo data URI was stripped by html/template")
	}
}

func TestRenderHTMLWeeklyTotal(t *testing.T) {
	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("Task A")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	user := &actitime.User{FullName: "Max Mustermann", Department: "Professional Services"}

	rep.ShowTotal = false
	htmlOff, err := RenderHTML(rep, user)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if strings.Contains(htmlOff, "Wochenstunden") {
		t.Errorf("expected no Wochenstunden when ShowTotal is false")
	}

	rep.ShowTotal = true
	htmlOn, err := RenderHTML(rep, user)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(htmlOn, "Wochenstunden") || !strings.Contains(htmlOn, "08:00") {
		t.Errorf("expected Wochenstunden with weekly total when ShowTotal is true")
	}
}
