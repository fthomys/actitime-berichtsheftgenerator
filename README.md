# Berichtsheft Generator

> [!NOTE]
> This is a personal tool tailored to one specific actiTIME instance and report
> layout (fixed department logos, German Ausbildungsnachweis format, NETWAYS
> specifics). It is published for reference, not as a general-purpose product, and
> is not intended for self-hosting or reuse by others. No support is provided.
> The source is available for viewing only and is **not** open source. See
> [LICENSE](LICENSE).

## Configuration

All configuration is via environment variables. See `.env.example` for the full
list. Required: `ACTITIME_USERNAME`, `ACTITIME_PASSWORD`, `AUSBILDUNGSBEGINN`.
For the mailing modes also: `SMTP_HOST`, `SMTP_FROM`, `SMTP_TO`.

Note: the actiTIME password must not contain a colon (`:`).

`SMTP_TO` accepts one or more recipients separated by comma or semicolon.
`SMTP_CC` and `SMTP_BCC` are optional and use the same format.

Transient actiTIME/SMTP failures (network, timeout, HTTP 5xx/429, temporary SMTP
errors) are retried with exponential backoff. Authentication errors and other 4xx
responses are not retried. Tune with `RETRY_ATTEMPTS` (default 3) and
`RETRY_BACKOFF` (default `2s`).

Set `REPORT_SHOW_TOTAL=true` to print the weekly hour sum in the report header
(opt-in, off by default).

Logging is structured via `LOG_LEVEL` (`debug`, `info` default, `warn`, `error`)
and `LOG_FORMAT` (`text` default, or `json`).

## Running

### Locally

A `.env` file in the working directory is loaded automatically (real
environment variables take precedence over it). Copy `.env.example` to `.env`
and fill it in.

```sh
go build -o berichtsheft .

# Local PDF mode: write the PDF to disk, no mail (SMTP config not required).
# Needs Chrome/Chromium present; set CHROME_PATH if it is not auto-detected.
./berichtsheft --pdf
./berichtsheft --pdf --out ./out

# Any past week: give a date, the week's Monday-Friday is derived automatically.
./berichtsheft --pdf --weekdate 2026-05-20

# Every week since Ausbildungsbeginn: one PDF per week into the output dir.
./berichtsheft --all --out ./out

# Same, but as a single combined PDF (one page per week).
./berichtsheft --all --combined --out ./out

# One real run now (sends the email):
./berichtsheft --once

# Send a reminder for incomplete days of the current week now:
./berichtsheft --remind

# Send a reminder if today is not fully booked yet:
./berichtsheft --remind-daily

# Verify config, actiTIME login and SMTP without sending anything:
./berichtsheft --check

# Long-running scheduler (default; report + reminder per their cron vars):
./berichtsheft
```

Flags:

- `--check` verify configuration, the actiTIME login and the SMTP connection (dial + auth, no mail sent), logging OK/FAIL per step. Exits 0 if everything passes, 1 on the first failure. Also used as the Docker healthcheck.
- `--pdf` write the PDF to the filesystem without sending mail, then exit.
- `--all` write one PDF per week since `AUSBILDUNGSBEGINN` (up to the most recent completed week), then exit. No SMTP needed; empty weeks are skipped.
- `--combined` with `--all`: write a single PDF (one page per week) instead of one file per week. Named `<firstMonday>_<lastFriday>.pdf`.
- `--out DIR` output directory for `--pdf` and `--all` (default current directory).
- `--once` send a single report immediately and exit.
- `--remind` send a reminder mail for incomplete days of the current week, then exit.
- `--remind-daily` send a reminder mail if today is not fully booked yet (booked below the planned hours for today), then exit. Non-working days are skipped. Schedule it via `DAILY_REMINDER_CRON` at your desired cutoff time (e.g. 16:30).
- `--weekdate YYYY-MM-DD` report the week containing this date instead of the most recent one (works with `--pdf` and `--once`; ignored by the scheduler).
- `--env FILE` path to the .env file to load (default `.env`, ignored if missing).

### Docker

```sh
docker build -t berichtsheft .
docker run -d --restart=always --env-file .env berichtsheft
```

The image bundles Chromium and sets `CHROME_PATH`. The container stays up and
fires on the schedule; no port is exposed. A `HEALTHCHECK` runs `--check` every
6 hours so Docker reports the container unhealthy if actiTIME or SMTP break.

CI (`.github/workflows/docker-publish.yml`) runs the tests and, on pushes to the
default branch and on `v*` tags, builds and pushes the image to GHCR
(`ghcr.io/<owner>/berichtsheft-generator`) for the author's own deployment.

### Docker Compose

```sh
docker compose pull                 # fetch the latest published image from GHCR
docker compose up -d                # long-running scheduler (report + reminders)
docker compose logs -f              # follow the logs
docker compose run --rm berichtsheft --remind        # one-off weekly reminder
docker compose run --rm berichtsheft --remind-daily  # one-off daily reminder
docker compose run --rm berichtsheft --check         # verify config/actiTIME/SMTP
```

The compose service runs the prebuilt GHCR image (`pull_policy: always`, no local
build). Config comes from `.env` via `env_file`, and `CHROME_PATH=/usr/bin/chromium`
is forced so a host-only `CHROME_PATH` in your `.env` (e.g. a macOS path) does not
leak into the container.

For local development, `docker-compose.dev.yml` builds the image from source and
mounts `./out` so `--pdf` / `--all` runs land on the host:

```sh
docker compose -f docker-compose.dev.yml run --rm berichtsheft --pdf --out /out
docker compose -f docker-compose.dev.yml run --rm berichtsheft --all --out /out
```

## Scheduling

`SCHEDULE_CRON` is a standard 5-field cron expression evaluated in `TZ`
(default `Europe/Berlin`):

- `0 18 * * 0` every Sunday 18:00 (default)
- `0 17 * * 5` every Friday 17:00
- `off` (or `none` / `disabled`) disables auto-sending. The container stays up so
  you can still trigger `--once` / `--pdf` / `--all` manually; no SMTP is required
  in this case.

`REMINDER_CRON` is a second, independent cron for a reminder mail that lists the
incomplete days of the *current* week. A weekday is flagged when the booked time
is below actiTIME's planned hours for that day (from the `/users/{id}/schedule`
endpoint); nonworking days (weekends and public holidays, planned 0) are skipped
automatically, so no false alarms on holidays. It is `off` by default. The
reminder is only sent when there is at least one incomplete day.

`DAILY_REMINDER_CRON` is a third, independent cron for a daily nudge that checks
*today only*: it fires when today is not fully booked yet at run time (booked
below the planned hours for today) and is skipped on non-working days. Set the
cron to the cutoff time you want, e.g. `30 16 * * 1-5` for weekdays at 16:30. It
is `off` by default and runs in the same long-running daemon as the other
schedules; if all three are `off` the container idles.

To verify the scheduler quickly, set it to a near-future minute, confirm the
run, then restore the weekly value.

## Makefile

Thin wrappers around the `go` and `docker compose` commands:

```sh
make build          # build the berichtsheft binary
make test           # go test ./...
make vet            # go vet ./...
make tidy           # go mod tidy
make run            # go run . --once
make pdf            # go run . --pdf
make all            # go run . --all
make remind         # go run . --remind
make check          # go run . --check
make docker-build   # docker compose build
make compose-up     # docker compose up -d
make compose-logs   # docker compose logs -f
make clean          # remove the built binary
```

## Tests

```sh
go test ./...
```

## License

Copyright (c) 2026 Fabian Thomys, NETWAYS GmbH. All rights reserved.

Source-available, view-only. This is not open source: the code may be viewed for
reference, but use, copying, modification, and redistribution require prior
written permission. See [LICENSE](LICENSE) for the full terms.

AI was used in building parts of this project, in particular Anthropic's Claude
(Claude Code) for some of the implementation, refactoring, and documentation.
