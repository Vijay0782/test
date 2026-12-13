# Major Project

Two Flask web apps for travel safety:

| App | Folder | Port | Description |
|-----|--------|------|-------------|
| **Real-time-TRAVEL** | `Real-time-TRAVEL/` | 5001 | Live tracking, route + ETA, danger zones (admin-managed), OTP login |
| **RealTimeTravelPart2** | `RealTimeTravelPart2/` | 5000 | Safety app: check-in ("Are you safe?"), auto-emails to nearby hospitals, restaurants/tourist/hospitals nearby, travel buddy posts |

## Requirements

- Python 3.10+ (`python` or the `py` launcher on Windows)
- Google Maps API key (only for Real-time-TRAVEL)

## Setup

```bash
# 1. Install dependencies (run inside each app folder, or once globally)
pip install -r Real-time-TRAVEL/requirements.txt
pip install -r RealTimeTravelPart2/requirements.txt
```

## Configure

### Real-time-TRAVEL (`.env`)
```env
GOOGLE_MAPS_API_KEY=your_google_maps_key
SMTP_USER=your_email@gmail.com
SMTP_PASS=your_gmail_app_password
```

### RealTimeTravelPart2 (`.env`)
```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your_email@gmail.com
SMTP_PASS=your_gmail_app_password
SMTP_FROM=your_email@gmail.com
SECRET_KEY=change-me
```

If SMTP is not configured, emails (OTPs / emergency alerts) are printed to the
console instead so the app still works in dev.

## Run

```bash
# App 1 (danger zones / live tracking) — http://127.0.0.1:5001
py Real-time-TRAVEL/app.py

# App 2 (safety check-in) — http://127.0.0.1:5000
py RealTimeTravelPart2/app.py
```

### Default admin accounts

- **App 1:** managed via `admin.json` (any email listed there logs in as admin)
- **App 2:** `admin@gmail.com` / `admin123` (auto-created on first run)

## Notes

- Data is stored in local JSON files (`data/`, `users.json`, `danger_zones.json`).
  Back them up if you reset the repo.
- `RealTimeTravelPart2` starts a background monitor thread that sends emergency
  emails to nearby hospitals if a user does not respond to a check-in within
  5 minutes.
