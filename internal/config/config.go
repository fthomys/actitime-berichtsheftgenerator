package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"berichtsheft-generator/internal/logging"
)

type Config struct {
	ActiTimeBaseURL  string
	ActiTimeUsername string
	ActiTimePassword string

	Ausbildungsbeginn string

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPTo       []string
	SMTPCc       []string
	SMTPBcc      []string
	SMTPTLS      string

	ScheduleCron     string
	ScheduleDisabled bool

	ReminderCron     string
	ReminderDisabled bool

	DailyReminderCron     string
	DailyReminderDisabled bool
	DailyReminderMin      time.Duration

	RetryAttempts int
	RetryBackoff  time.Duration

	ReportShowTotal bool

	LogLevel  string
	LogFormat string

	Location *time.Location
}

type Mode int

const (
	ModeScheduler Mode = iota
	ModeOnce
	ModeLocal
	ModeCheck
)

func Load(mode Mode) (*Config, error) {
	c := &Config{
		ActiTimeBaseURL:   os.Getenv("ACTITIME_BASE_URL"),
		ActiTimeUsername:  os.Getenv("ACTITIME_USERNAME"),
		ActiTimePassword:  os.Getenv("ACTITIME_PASSWORD"),
		Ausbildungsbeginn: os.Getenv("AUSBILDUNGSBEGINN"),
		SMTPHost:          os.Getenv("SMTP_HOST"),
		SMTPUsername:      os.Getenv("SMTP_USERNAME"),
		SMTPPassword:      os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:          os.Getenv("SMTP_FROM"),
		SMTPTo:            splitList(os.Getenv("SMTP_TO")),
		SMTPCc:            splitList(os.Getenv("SMTP_CC")),
		SMTPBcc:           splitList(os.Getenv("SMTP_BCC")),
		SMTPTLS:           strings.ToLower(getEnv("SMTP_TLS", "starttls")),
		ScheduleCron:      getEnv("SCHEDULE_CRON", "0 18 * * 0"),
		ReminderCron:      getEnv("REMINDER_CRON", "off"),
		DailyReminderCron: getEnv("DAILY_REMINDER_CRON", "off"),
		ReportShowTotal:   getBool("REPORT_SHOW_TOTAL", false),
		LogLevel:          strings.ToLower(getEnv("LOG_LEVEL", "info")),
		LogFormat:         strings.ToLower(getEnv("LOG_FORMAT", "text")),
	}

	c.ScheduleDisabled = isDisabled(c.ScheduleCron)
	c.ReminderDisabled = isDisabled(c.ReminderCron)
	c.DailyReminderDisabled = isDisabled(c.DailyReminderCron)

	var problems []string
	require := func(name, value string) {
		if strings.TrimSpace(value) == "" {
			problems = append(problems, name+" is required")
		}
	}

	require("ACTITIME_USERNAME", c.ActiTimeUsername)
	require("ACTITIME_PASSWORD", c.ActiTimePassword)
	require("AUSBILDUNGSBEGINN", c.Ausbildungsbeginn)

	sendsMail := mode == ModeOnce ||
		mode == ModeCheck ||
		(mode == ModeScheduler && (!c.ScheduleDisabled || !c.ReminderDisabled || !c.DailyReminderDisabled))
	if sendsMail {
		require("SMTP_HOST", c.SMTPHost)
		require("SMTP_FROM", c.SMTPFrom)
		if len(c.SMTPTo) == 0 {
			problems = append(problems, "SMTP_TO is required")
		}
	}

	if strings.Contains(c.ActiTimePassword, ":") {
		problems = append(problems, "ACTITIME_PASSWORD must not contain a colon ':'")
	}

	if c.Ausbildungsbeginn != "" {
		if _, err := time.Parse("2006-01-02", c.Ausbildungsbeginn); err != nil {
			problems = append(problems, "AUSBILDUNGSBEGINN must be in YYYY-MM-DD format")
		}
	}

	port, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil || port <= 0 || port > 65535 {
		problems = append(problems, "SMTP_PORT must be a valid TCP port")
	}
	c.SMTPPort = port

	switch c.SMTPTLS {
	case "starttls", "ssl", "none":
	default:
		problems = append(problems, "SMTP_TLS must be one of starttls, ssl, none")
	}

	attempts, err := strconv.Atoi(getEnv("RETRY_ATTEMPTS", "3"))
	if err != nil || attempts < 1 {
		problems = append(problems, "RETRY_ATTEMPTS must be a positive integer")
	}
	c.RetryAttempts = attempts

	backoff, err := time.ParseDuration(getEnv("RETRY_BACKOFF", "2s"))
	if err != nil || backoff < 0 {
		problems = append(problems, "RETRY_BACKOFF must be a valid duration (e.g. 2s)")
	}
	c.RetryBackoff = backoff

	if v := strings.TrimSpace(os.Getenv("DAILY_REMINDER_MIN")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			problems = append(problems, "DAILY_REMINDER_MIN must be a valid non-negative duration (e.g. 4h)")
		}
		c.DailyReminderMin = d
	}

	if !logging.ValidLevel(c.LogLevel) {
		problems = append(problems, "LOG_LEVEL must be one of debug, info, warn, error")
	}
	if !logging.ValidFormat(c.LogFormat) {
		problems = append(problems, "LOG_FORMAT must be one of text, json")
	}

	tz := getEnv("TZ", "Europe/Berlin")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		problems = append(problems, fmt.Sprintf("TZ %q is not a known timezone", tz))
	}
	c.Location = loc

	if len(problems) > 0 {
		return nil, fmt.Errorf("invalid configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return c, nil
}

func isDisabled(cron string) bool {
	switch strings.ToLower(strings.TrimSpace(cron)) {
	case "", "off", "none", "disabled", "false", "no":
		return true
	}
	return false
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "":
		return fallback
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func splitList(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';'
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if trimmed := strings.TrimSpace(f); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
