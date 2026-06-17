package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"

	"berichtsheft-generator/internal/actitime"
	"berichtsheft-generator/internal/config"
	"berichtsheft-generator/internal/logging"
	"berichtsheft-generator/internal/mail"
	"berichtsheft-generator/internal/report"
)

var version = "dev"

func buildVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return v
		}
		var rev string
		var dirty bool
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
		if rev != "" {
			if len(rev) > 12 {
				rev = rev[:12]
			}
			if dirty {
				rev += "-dirty"
			}
			return rev
		}
	}
	return version
}

func main() {
	once := flag.Bool("once", false, "send one report now and exit")
	remind := flag.Bool("remind", false, "send a reminder for incomplete days of the current week now, then exit")
	remindDaily := flag.Bool("remind-daily", false, "send a reminder if today's time is not fully booked yet, then exit")
	pdf := flag.Bool("pdf", false, "write the PDF to the filesystem without sending mail, then exit")
	all := flag.Bool("all", false, "write one PDF per week since Ausbildungsbeginn to the output dir, then exit")
	combined := flag.Bool("combined", false, "with --all: write a single combined PDF (one page per week) instead of one file per week")
	check := flag.Bool("check", false, "verify config, actiTIME login and SMTP without sending anything, then exit")
	outDir := flag.String("out", ".", "output directory for --pdf and --all")
	weekdate := flag.String("weekdate", "", "report the week containing this date (YYYY-MM-DD) instead of the most recent week")
	envFile := flag.String("env", ".env", "path to a .env file to load (ignored if missing)")
	flag.Parse()

	if err := config.LoadDotEnv(*envFile); err != nil {
		slog.Error("could not read env file", "path", *envFile, "err", err)
		os.Exit(1)
	}

	logging.Setup(os.Getenv("LOG_LEVEL"), os.Getenv("LOG_FORMAT"))
	slog.Info("berichtsheft-generator starting", "version", buildVersion())

	var mode config.Mode
	switch {
	case *check:
		mode = config.ModeCheck
	case *all, *pdf:
		mode = config.ModeLocal
	case *once, *remind, *remindDaily:
		mode = config.ModeOnce
	default:
		mode = config.ModeScheduler
	}

	cfg, err := config.Load(mode)
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}

	slog.Info("configuration loaded",
		"mode", modeName(mode),
		"actitime_url", cfg.ActiTimeBaseURL,
		"actitime_user", cfg.ActiTimeUsername,
		"ausbildungsbeginn", cfg.Ausbildungsbeginn,
		"tz", cfg.Location.String(),
		"smtp_host", cfg.SMTPHost,
		"smtp_to", cfg.SMTPTo,
		"smtp_cc", cfg.SMTPCc,
		"smtp_bcc", cfg.SMTPBcc,
		"schedule", cfg.ScheduleCron,
		"reminder", cfg.ReminderCron,
		"daily_reminder", cfg.DailyReminderCron,
		"retry_attempts", cfg.RetryAttempts,
		"retry_backoff", cfg.RetryBackoff,
		"show_total", cfg.ReportShowTotal,
		"log_level", cfg.LogLevel,
		"log_format", cfg.LogFormat,
	)

	switch {
	case *check:
		if err := runCheck(cfg); err != nil {
			slog.Error("check failed", "err", err)
			os.Exit(1)
		}
	case *all:
		if err := runAll(cfg, *outDir, *combined); err != nil {
			slog.Error("generate-all failed", "err", err)
			os.Exit(1)
		}
	case *pdf:
		if *combined {
			slog.Warn("ignoring --combined; it only applies to --all")
		}
		from, to, err := resolveRange(cfg, *weekdate)
		if err != nil {
			slog.Error("could not resolve week range", "err", err)
			os.Exit(1)
		}
		if err := generatePDF(cfg, *outDir, from, to); err != nil {
			slog.Error("pdf generation failed", "err", err)
			os.Exit(1)
		}
	case *remind:
		if err := runReminder(context.Background(), cfg); err != nil {
			slog.Error("reminder failed", "err", err)
			os.Exit(1)
		}
	case *remindDaily:
		if err := runDailyReminder(context.Background(), cfg); err != nil {
			slog.Error("daily reminder failed", "err", err)
			os.Exit(1)
		}
	case *once:
		from, to, err := resolveRange(cfg, *weekdate)
		if err != nil {
			slog.Error("could not resolve week range", "err", err)
			os.Exit(1)
		}
		if err := runAndNotify(cfg, from, to); err != nil {
			slog.Error("run failed", "err", err)
			os.Exit(1)
		}
	default:
		if *weekdate != "" {
			slog.Warn("ignoring --weekdate in scheduler mode; each run uses the most recent week")
		}
		runScheduler(cfg)
	}
}

func modeName(m config.Mode) string {
	switch m {
	case config.ModeCheck:
		return "check"
	case config.ModeLocal:
		return "local"
	case config.ModeOnce:
		return "once"
	default:
		return "scheduler"
	}
}

func newActiTime(cfg *config.Config) *actitime.Client {
	return actitime.New(cfg.ActiTimeBaseURL, cfg.ActiTimeUsername, cfg.ActiTimePassword, cfg.RetryAttempts, cfg.RetryBackoff)
}

func runCheck(cfg *config.Config) error {
	log := slog.With("component", "check")

	log.Info("check: configuration", "result", "OK")

	client := newActiTime(cfg)
	user, err := client.FetchUser(context.Background(), cfg.ActiTimeUsername)
	if err != nil {
		log.Error("check: actiTIME login", "result", "FAIL", "err", err)
		return err
	}
	log.Info("check: actiTIME login", "result", "OK", "user", user.FullName, "department", user.Department)

	if err := mail.Verify(cfg); err != nil {
		log.Error("check: SMTP", "result", "FAIL", "err", err)
		return err
	}
	log.Info("check: SMTP", "result", "OK")

	log.Info("check passed: all systems OK")
	return nil
}

func resolveRange(cfg *config.Config, weekdate string) (string, string, error) {
	if weekdate == "" {
		from, to := report.DefaultWeekRange(time.Now().In(cfg.Location))
		return from, to, nil
	}
	d, err := report.ParseWeekdate(weekdate)
	if err != nil {
		return "", "", err
	}
	from, to := report.WeekRangeForDate(d)
	return from, to, nil
}

func runScheduler(cfg *config.Config) {
	log := slog.With("component", "scheduler")

	if cfg.ScheduleDisabled && cfg.ReminderDisabled && cfg.DailyReminderDisabled {
		log.Info("report and reminder schedules disabled; idle, use --once / --remind / --remind-daily / --pdf / --all for manual runs")
		waitForSignal()
		log.Info("shutting down")
		return
	}

	c := cron.New(cron.WithLocation(cfg.Location))

	if cfg.ScheduleDisabled {
		log.Info("report schedule: off")
	} else {
		_, err := c.AddFunc(cfg.ScheduleCron, func() {
			log.Info("scheduled report run starting")
			from, to := report.DefaultWeekRange(time.Now().In(cfg.Location))
			if err := runAndNotify(cfg, from, to); err != nil {
				log.Error("scheduled run failed", "err", err)
			}
		})
		if err != nil {
			log.Error("invalid SCHEDULE_CRON", "value", cfg.ScheduleCron, "err", err)
			os.Exit(1)
		}
		log.Info("report schedule active", "cron", cfg.ScheduleCron)
	}

	if cfg.ReminderDisabled {
		log.Info("reminder schedule: off")
	} else {
		_, err := c.AddFunc(cfg.ReminderCron, func() {
			log.Info("scheduled reminder run starting")
			if err := runReminder(context.Background(), cfg); err != nil {
				log.Error("reminder run failed", "err", err)
			}
		})
		if err != nil {
			log.Error("invalid REMINDER_CRON", "value", cfg.ReminderCron, "err", err)
			os.Exit(1)
		}
		log.Info("reminder schedule active", "cron", cfg.ReminderCron)
	}

	if cfg.DailyReminderDisabled {
		log.Info("daily reminder schedule: off")
	} else {
		_, err := c.AddFunc(cfg.DailyReminderCron, func() {
			log.Info("scheduled daily reminder run starting")
			if err := runDailyReminder(context.Background(), cfg); err != nil {
				log.Error("daily reminder run failed", "err", err)
			}
		})
		if err != nil {
			log.Error("invalid DAILY_REMINDER_CRON", "value", cfg.DailyReminderCron, "err", err)
			os.Exit(1)
		}
		log.Info("daily reminder schedule active", "cron", cfg.DailyReminderCron)
	}

	c.Start()
	log.Info("scheduler started; waiting for next run", "tz", cfg.Location.String())

	waitForSignal()

	log.Info("shutting down")
	<-c.Stop().Done()
}

func runReminder(ctx context.Context, cfg *config.Config) error {
	log := slog.With("component", "reminder")

	from, to := report.WeekRangeForDate(time.Now().In(cfg.Location))
	log.Info("checking current week for incomplete days", "from", from, "to", to)

	client := newActiTime(cfg)
	user, err := client.FetchUser(ctx, cfg.ActiTimeUsername)
	if err != nil {
		return err
	}

	rep, err := fetchWeek(ctx, client, user, cfg, from, to)
	if err != nil {
		return err
	}

	schedule, err := client.FetchSchedule(ctx, user.ID, from, to)
	if err != nil {
		return err
	}

	days, err := report.IncompleteDays(rep, from, schedule, time.Now().In(cfg.Location))
	if err != nil {
		return err
	}
	if len(days) == 0 {
		log.Info("current week complete, no reminder needed")
		return nil
	}

	subject, body := buildReminder(from, to, days)
	if err := mail.Send(cfg, subject, body, nil); err != nil {
		return err
	}
	log.Info("reminder sent", "incomplete_days", len(days), "to", cfg.SMTPTo)
	return nil
}

func buildReminder(from, to string, days []report.DayStatus) (string, string) {
	subject := "Berichtsheft-Reminder: unvollständige Zeiten " + from + " - " + to

	var b strings.Builder
	b.WriteString("Diese Tage der aktuellen Woche sind noch unvollständig:\n\n")
	for _, d := range days {
		if d.Minutes == 0 {
			b.WriteString("  - " + d.Weekday + ", " + d.Date + ": kein Eintrag (Soll " + d.ExpectedTime + ")\n")
		} else {
			b.WriteString("  - " + d.Weekday + ", " + d.Date + ": " + d.Time + " von " + d.ExpectedTime + "\n")
		}
	}
	b.WriteString("\nBitte in actiTIME nachtragen.\n")
	return subject, b.String()
}

func runDailyReminder(ctx context.Context, cfg *config.Config) error {
	log := slog.With("component", "reminder")

	now := time.Now().In(cfg.Location)
	from, to := report.WeekRangeForDate(now)
	log.Info("checking today for unbooked time", "date", now.Format("2006-01-02"))

	client := newActiTime(cfg)
	user, err := client.FetchUser(ctx, cfg.ActiTimeUsername)
	if err != nil {
		return err
	}

	rep, err := fetchWeek(ctx, client, user, cfg, from, to)
	if err != nil {
		return err
	}

	schedule, err := client.FetchSchedule(ctx, user.ID, from, to)
	if err != nil {
		return err
	}

	day := report.IncompleteToday(rep, schedule, now, int(cfg.DailyReminderMin/time.Minute))
	if day == nil {
		log.Info("today complete or non-working day, no reminder needed")
		return nil
	}

	subject, body := buildDailyReminder(*day)
	if err := mail.Send(cfg, subject, body, nil); err != nil {
		return err
	}
	log.Info("daily reminder sent", "date", day.Date, "to", cfg.SMTPTo)
	return nil
}

func buildDailyReminder(d report.DayStatus) (string, string) {
	subject := "Berichtsheft-Reminder: heute (" + d.Date + ") noch nicht ausgefüllt"

	var b strings.Builder
	if d.Minutes == 0 {
		b.WriteString("Für heute (" + d.Weekday + ", " + d.Date + ") ist noch kein Eintrag in actiTIME vorhanden (Soll " + d.ExpectedTime + ").\n")
	} else {
		b.WriteString("Für heute (" + d.Weekday + ", " + d.Date + ") sind erst " + d.Time + " von " + d.ExpectedTime + " gebucht.\n")
	}
	b.WriteString("\nBitte in actiTIME nachtragen.\n")
	return subject, b.String()
}

func waitForSignal() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
}

func runAndNotify(cfg *config.Config, from, to string) error {
	err := sendReport(context.Background(), cfg, from, to)
	if err != nil {
		notifyErr := mail.Send(cfg,
			"Berichtsheft fehlgeschlagen",
			"Die automatische Berichtsheft-Erzeugung ist fehlgeschlagen:\n\n"+err.Error(),
			nil,
		)
		if notifyErr != nil {
			slog.Error("could not send failure notification", "err", notifyErr)
		}
	}
	return err
}

func sendReport(ctx context.Context, cfg *config.Config, from, to string) error {
	log := slog.With("component", "report")

	rep, user, err := fetchReport(ctx, cfg, from, to)
	if err != nil {
		return err
	}

	if len(rep.Weeks) == 0 {
		msg := "Keine Zeiteinträge für den Zeitraum " + from + " bis " + to + " gefunden."
		log.Warn("no entries for range", "from", from, "to", to)
		return mail.Send(cfg, "Berichtsheft "+from+" - "+to+" (keine Einträge)", msg, nil)
	}

	pdf, filename, err := renderPDF(ctx, rep, user)
	if err != nil {
		return err
	}

	rangeFrom, rangeTo := rep.DateRange()
	subject := "Berichtsheft " + rangeFrom + " - " + rangeTo

	summary, err := buildSaldoSummary(ctx, cfg, user, from, to)
	if err != nil {
		log.Warn("could not compute saldo summary; sending report without it", "err", err)
		summary = nil
	}

	body := buildBody(rangeFrom, rangeTo, rep.Warnings, summary)
	if err := mail.Send(cfg, subject, body, &mail.Attachment{Name: filename, Data: pdf}); err != nil {
		return err
	}
	log.Info("report sent", "file", filename, "to", cfg.SMTPTo)
	return nil
}

type saldoSummary struct {
	Ausbildungsjahr      int
	Week                 report.Saldo
	Month                report.Saldo
	Year                 report.Saldo
	AusbildungsjahrSaldo report.Saldo
}

func buildSaldoSummary(ctx context.Context, cfg *config.Config, user *actitime.User, weekFrom, weekTo string) (*saldoSummary, error) {
	client := newActiTime(cfg)

	end, err := time.Parse("2006-01-02", weekTo)
	if err != nil {
		return nil, err
	}
	weekStart, err := time.Parse("2006-01-02", weekFrom)
	if err != nil {
		return nil, err
	}

	ajNum, err := report.Ausbildungsjahr(cfg.Ausbildungsbeginn, end)
	if err != nil {
		return nil, err
	}
	ajStart, err := report.AusbildungsjahrStart(cfg.Ausbildungsbeginn, end)
	if err != nil {
		return nil, err
	}

	yearStart := time.Date(end.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	walkStart := ajStart
	if yearStart.Before(walkStart) {
		walkStart = yearStart
	}

	var aj, year, month report.Saldo
	for cur := firstOfMonth(walkStart); !cur.After(end); cur = firstOfMonth(cur).AddDate(0, 1, 0) {
		chunkEnd := lastOfMonth(cur)
		if chunkEnd.After(end) {
			chunkEnd = end
		}
		s, err := chunkSaldo(ctx, client, user.ID, cur, chunkEnd)
		if err != nil {
			return nil, err
		}
		if !cur.Before(ajStart) {
			aj.Ist += s.Ist
			aj.Soll += s.Soll
		}
		if !cur.Before(yearStart) {
			year.Ist += s.Ist
			year.Soll += s.Soll
		}
		month = s
	}

	week, err := chunkSaldo(ctx, client, user.ID, weekStart, end)
	if err != nil {
		return nil, err
	}

	return &saldoSummary{
		Ausbildungsjahr:      ajNum,
		Week:                 week,
		Month:                month,
		Year:                 year,
		AusbildungsjahrSaldo: aj,
	}, nil
}

func firstOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func lastOfMonth(t time.Time) time.Time {
	return firstOfMonth(t).AddDate(0, 1, -1)
}

func chunkSaldo(ctx context.Context, client *actitime.Client, userID int, from, to time.Time) (report.Saldo, error) {
	fromYMD := from.Format("2006-01-02")
	toYMD := to.Format("2006-01-02")

	timetracks, err := client.FetchTimetrack(ctx, userID, fromYMD, toYMD)
	if err != nil {
		return report.Saldo{}, err
	}
	leave, err := client.FetchLeavetime(ctx, userID, fromYMD, toYMD)
	if err != nil {
		return report.Saldo{}, err
	}
	schedule, err := client.FetchSchedule(ctx, userID, fromYMD, toYMD)
	if err != nil {
		return report.Saldo{}, err
	}
	return report.SumSaldo(timetracks, leave, schedule), nil
}

func generatePDF(cfg *config.Config, outDir, from, to string) error {
	log := slog.With("component", "report")

	ctx := context.Background()
	rep, user, err := fetchReport(ctx, cfg, from, to)
	if err != nil {
		return err
	}
	if len(rep.Weeks) == 0 {
		log.Warn("no entries for range; nothing to write", "from", from, "to", to)
		return nil
	}

	pdf, filename, err := renderPDF(ctx, rep, user)
	if err != nil {
		return err
	}

	path := filepath.Join(outDir, filename)
	if err := os.WriteFile(path, pdf, 0o644); err != nil {
		return err
	}
	log.Info("wrote PDF", "path", path, "bytes", len(pdf))
	return nil
}

func fetchReport(ctx context.Context, cfg *config.Config, from, to string) (*report.Report, *actitime.User, error) {
	log := slog.With("component", "report")
	log.Info("generating report", "from", from, "to", to)

	client := newActiTime(cfg)

	user, err := client.FetchUser(ctx, cfg.ActiTimeUsername)
	if err != nil {
		return nil, nil, err
	}

	log.Info("actiTIME user resolved", "name", user.FullName, "department", user.Department)

	rep, err := fetchWeek(ctx, client, user, cfg, from, to)
	if err != nil {
		return nil, nil, err
	}
	return rep, user, nil
}

func fetchWeek(ctx context.Context, client *actitime.Client, user *actitime.User, cfg *config.Config, from, to string) (*report.Report, error) {
	timetracks, err := client.FetchTimetrack(ctx, user.ID, from, to)
	if err != nil {
		return nil, err
	}
	leave, err := client.FetchLeavetime(ctx, user.ID, from, to)
	if err != nil {
		return nil, err
	}
	rep, err := report.Build(timetracks, leave, cfg.Ausbildungsbeginn)
	if err != nil {
		return nil, err
	}
	rep.ShowTotal = cfg.ReportShowTotal
	return rep, nil
}

func runAll(cfg *config.Config, outDir string, combined bool) error {
	log := slog.With("component", "report")
	ctx := context.Background()

	client := newActiTime(cfg)
	user, err := client.FetchUser(ctx, cfg.ActiTimeUsername)
	if err != nil {
		return err
	}
	log.Info("actiTIME user resolved", "name", user.FullName, "department", user.Department)

	ranges, err := report.AllWeekRanges(cfg.Ausbildungsbeginn, time.Now().In(cfg.Location))
	if err != nil {
		return err
	}
	log.Info("generating all weeks", "weeks", len(ranges), "since", cfg.Ausbildungsbeginn, "out", outDir)

	renderer, err := report.NewPDFRenderer(ctx)
	if err != nil {
		return err
	}
	defer renderer.Close()

	if combined {
		return runAllCombined(ctx, client, user, cfg, renderer, ranges, outDir)
	}

	var written, empty, failed int
	for _, wr := range ranges {
		from, to := wr[0], wr[1]

		rep, err := fetchWeek(ctx, client, user, cfg, from, to)
		if err != nil {
			log.Error("week fetch failed", "week", from, "err", err)
			failed++
			continue
		}
		if len(rep.Weeks) == 0 {
			empty++
			continue
		}

		htmlDoc, err := report.RenderHTML(rep, user)
		if err != nil {
			log.Error("week render failed", "week", from, "err", err)
			failed++
			continue
		}
		pdf, err := renderer.Render(htmlDoc)
		if err != nil {
			log.Error("week pdf failed", "week", from, "err", err)
			failed++
			continue
		}

		filename := from + "_" + to + ".pdf"
		if err := os.WriteFile(filepath.Join(outDir, filename), pdf, 0o644); err != nil {
			return err
		}
		written++
		log.Info("wrote PDF", "file", filename)
	}

	log.Info("generate-all done", "written", written, "empty_skipped", empty, "failed", failed)
	return nil
}

func runAllCombined(ctx context.Context, client *actitime.Client, user *actitime.User, cfg *config.Config, renderer *report.PDFRenderer, ranges [][2]string, outDir string) error {
	log := slog.With("component", "report")

	var weeks []report.Week
	var warnings []string
	var firstFrom, lastTo string
	var empty, failed int

	for _, wr := range ranges {
		from, to := wr[0], wr[1]

		rep, err := fetchWeek(ctx, client, user, cfg, from, to)
		if err != nil {
			log.Error("week fetch failed", "week", from, "err", err)
			failed++
			continue
		}
		if len(rep.Weeks) == 0 {
			empty++
			continue
		}

		weeks = append(weeks, rep.Weeks...)
		warnings = append(warnings, rep.Warnings...)
		if firstFrom == "" {
			firstFrom = from
		}
		lastTo = to
	}

	if len(weeks) == 0 {
		log.Warn("no weeks with entries; nothing to write")
		return nil
	}

	htmlDoc, err := report.RenderHTML(&report.Report{Weeks: weeks, Warnings: warnings, ShowTotal: cfg.ReportShowTotal}, user)
	if err != nil {
		return err
	}
	pdf, err := renderer.Render(htmlDoc)
	if err != nil {
		return err
	}

	filename := firstFrom + "_" + lastTo + ".pdf"
	if err := os.WriteFile(filepath.Join(outDir, filename), pdf, 0o644); err != nil {
		return err
	}
	log.Info("wrote combined PDF", "file", filename, "weeks", len(weeks), "empty_skipped", empty, "failed", failed)
	return nil
}

func renderPDF(ctx context.Context, rep *report.Report, user *actitime.User) ([]byte, string, error) {
	htmlDoc, err := report.RenderHTML(rep, user)
	if err != nil {
		return nil, "", err
	}
	pdf, err := report.HTMLToPDF(ctx, htmlDoc)
	if err != nil {
		return nil, "", err
	}
	from, to := rep.DateRange()
	return pdf, from + "_" + to + ".pdf", nil
}

func buildBody(from, to string, warnings []string, sum *saldoSummary) string {
	var b strings.Builder
	b.WriteString("Anbei das Berichtsheft für den Zeitraum " + from + " bis " + to + ".\n")
	if sum != nil {
		b.WriteString("\nAusbildungsjahr: " + strconv.Itoa(sum.Ausbildungsjahr) + "\n")
		b.WriteString("Wochensaldo: " + sum.Week.BalanceHM() + " (Ist " + sum.Week.IstHM() + " / Soll " + sum.Week.SollHM() + ")\n")
		b.WriteString("Monatssaldo: " + sum.Month.BalanceHM() + " (Ist " + sum.Month.IstHM() + " / Soll " + sum.Month.SollHM() + ")\n")
		b.WriteString("Jahressaldo: " + sum.Year.BalanceHM() + " (Ist " + sum.Year.IstHM() + " / Soll " + sum.Year.SollHM() + ")\n")
		b.WriteString("Ausbildungsjahressaldo: " + sum.AusbildungsjahrSaldo.BalanceHM() + " (Ist " + sum.AusbildungsjahrSaldo.IstHM() + " / Soll " + sum.AusbildungsjahrSaldo.SollHM() + ")\n")
	}
	if len(warnings) > 0 {
		b.WriteString("\nHinweise:\n")
		for _, w := range warnings {
			b.WriteString("  - " + w + "\n")
		}
	}
	return b.String()
}
