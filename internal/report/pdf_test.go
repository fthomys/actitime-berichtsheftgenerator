package report

import (
	"bytes"
	"context"
	"os"
	"testing"

	"berichtsheft-generator/internal/actitime"
)

var chromeCandidates = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
	"/usr/bin/chromium",
	"/usr/bin/chromium-browser",
	"/usr/bin/google-chrome",
}

func findChrome() string {
	if p := os.Getenv("CHROME_PATH"); p != "" {
		return p
	}
	for _, p := range chromeCandidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func TestHTMLToPDFIntegration(t *testing.T) {
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no Chrome/Chromium binary found; skipping PDF integration test")
	}
	t.Setenv("CHROME_PATH", chrome)

	tts := []actitime.TimetrackDay{
		{Date: "2026-06-08", Records: []actitime.Record{{Time: 480, Comment: sp("Task A")}}},
		{Date: "2026-06-12", Records: []actitime.Record{{Time: 480, Comment: sp("Friday work")}}},
	}
	rep, err := Build(tts, nil, "2025-09-01")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	html, err := RenderHTML(rep, &actitime.User{FullName: "Max Mustermann", Department: "ITSM"})
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}

	pdf, err := HTMLToPDF(context.Background(), html)
	if err != nil {
		t.Fatalf("HTMLToPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatalf("output is not a PDF (len=%d)", len(pdf))
	}
	t.Logf("generated %d byte PDF", len(pdf))
}
