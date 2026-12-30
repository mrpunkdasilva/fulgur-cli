# CLI Guide

## 1. Installation

### One-line installer (Linux / macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/mrpunkdasilva/fulgur/main/install.sh | sh
```

### Via Go or local clone

Requires Go `1.23+`:

```bash
go install github.com/mrpunkdasilva/fulgur@latest
# or from a local clone:
make install
```

Ensure `~/.local/bin` (or `$(go env GOPATH)/bin`) is on your `PATH`.

## 2. Global Flags

- `--root <path>` — override automatic `opala-consultoria` root detection (walks up to find `projects/_template/`).
- `--json` — emit structured JSON for scripts and automation.
- `-h, --help` — show help for any command.

## 3. Command Reference

### Scaffolding (`fulgur new`)

```bash
# New client project from projects/_template/
fulgur new project --slug acme --name "Acme Clinic" --web next --api next --ticket 3500 --goal "Increase WhatsApp bookings"

# Duo-style MVVM feature (Ametista-only, zero raw <div>)
fulgur new feature --target "projects/acme/web/src/app/(protected)" --name booking-history

# Clean Architecture API module
fulgur new api --target projects/acme/web/src/app/api --name booking --mode next

# Next numbered Sprint and matching Retro
fulgur new sprint --project projects/acme --goal "Ship MVP booking flow" --days 7

# Next numbered ADR
fulgur new adr --project projects/acme --title "Use PostgreSQL" --story US-01

# LGPD-gated case study draft & 4-channel repurposing pack
fulgur new case-study --project projects/acme
```

### Policy Gates (`fulgur check`)

Exit code `2` indicates policy failures; `0` means no failures (warnings may still be printed).

```bash
fulgur check ametista projects/acme/web
fulgur check secrets projects/acme
fulgur check secrets . --json
```

### Status & GitHub Helpers

```bash
fulgur status
fulgur status acme --json
fulgur github labels --repo opalacorp/acme --dry-run
```
