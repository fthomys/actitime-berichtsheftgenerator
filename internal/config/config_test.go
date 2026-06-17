package config

import (
	"reflect"
	"testing"
)

func TestSplitList(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a@x.de", []string{"a@x.de"}},
		{"a@x.de,b@x.de", []string{"a@x.de", "b@x.de"}},
		{"a@x.de; b@x.de ;c@x.de", []string{"a@x.de", "b@x.de", "c@x.de"}},
		{" , ; ", nil},
	}
	for _, c := range cases {
		got := splitList(c.in)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitList(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("ACTITIME_USERNAME", "user")
	t.Setenv("ACTITIME_PASSWORD", "pw")
	t.Setenv("AUSBILDUNGSBEGINN", "2024-09-01")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_FROM", "from@example.com")
}

func TestLoadParsesRecipients(t *testing.T) {
	setRequired(t)
	t.Setenv("SMTP_TO", "a@x.de, b@x.de")
	t.Setenv("SMTP_CC", "c@x.de;d@x.de")
	t.Setenv("SMTP_BCC", "e@x.de")

	cfg, err := Load(ModeOnce)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(cfg.SMTPTo, []string{"a@x.de", "b@x.de"}) {
		t.Errorf("SMTPTo = %v", cfg.SMTPTo)
	}
	if !reflect.DeepEqual(cfg.SMTPCc, []string{"c@x.de", "d@x.de"}) {
		t.Errorf("SMTPCc = %v", cfg.SMTPCc)
	}
	if !reflect.DeepEqual(cfg.SMTPBcc, []string{"e@x.de"}) {
		t.Errorf("SMTPBcc = %v", cfg.SMTPBcc)
	}
}

func TestLoadRequiresRecipientWhenSending(t *testing.T) {
	setRequired(t)
	t.Setenv("SMTP_TO", "")

	if _, err := Load(ModeOnce); err == nil {
		t.Fatal("expected error when SMTP_TO missing in sending mode")
	}
}

func TestLoadDefaultsRetryAndShowTotal(t *testing.T) {
	setRequired(t)
	t.Setenv("SMTP_TO", "a@x.de")

	cfg, err := Load(ModeOnce)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RetryAttempts != 3 {
		t.Errorf("RetryAttempts = %d, want 3", cfg.RetryAttempts)
	}
	if cfg.RetryBackoff.String() != "2s" {
		t.Errorf("RetryBackoff = %s, want 2s", cfg.RetryBackoff)
	}
	if cfg.ReportShowTotal {
		t.Errorf("ReportShowTotal should default to false")
	}
}
