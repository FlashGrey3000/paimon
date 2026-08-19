# paimon
Paimon is a personal event orchestration daemon

<p align="center">
  <img src="paimon-logo.png" alt="Paimon logo" width="300">
</p>

# Features
## What can it do right now?
- Pre-loaded 7A timetable
- Join online classes for you
- Mark your project attendance on LMS

## How It Works

Paimon runs as a long-lived daemon. It reads a recurring weekly schedule, determines the next task to execute, waits until that time, and dispatches the configured action.  

When started during an active `online_class` or `lms_attendance` window, Paimon dispatches that task immediately. An online class remains open only for its remaining duration.

Currently, actions can include logging, shell scripts, and browser automation.

Time-bound actions use `params.duration_minutes` as their active window. For example, an online class scheduled at 08:00 with a 90-minute duration can be joined immediately when Paimon starts any time before 09:30. LMS attendance tasks use the same setting to define when an attendance attempt is still valid.

# Getting Started
## Requirements
- Go
- Python
- uv
- Playwright
- Chromium browser

## Installation
```sh
git clone https://github.com/FlashGrey3000/paimon
cd paimon

go build ./cmd/paimon
```

## Environment Variables
Check out the `automation/.env.example` file and create a `automation/.env` file for yourself.

```
ONLINE_CLASS_USERNAME=...
ONLINE_CLASS_PASSWORD=...

ONLINE_CLASS_ROLL_NUMBER=...
ONLINE_CLASS_SECTION=...
ONLINE_CLASS_URL=...

LMS_USERNAME=...
LMS_PASSWORD=...
LMS_URL=...
```

## Scheduled Configuration
Currently only the 7A semester timetable exists. You can make changes to it if you'd like, or create your own.

> paimon also supports running arbitrary shell scripts, and can be extended for more such processes. This lets you customize paimon to the max.

## Running paimon
```sh
go run cmd/paimon/main.go
```

# Running paimon as a daemon
This was the intended usecase for paimon initially and this is how I use paimon.  

## 1. Build paimon
```sh
go build -o paimon ./cmd/paimon
```

## 2. Place the binary
I would prefer a the `~/.local/bin` directory

```sh
mkdir -p ~/.local/bin
cp paimon ~/.local/bin/paimon
```

## 3. Create a user systemd service
```sh
mkdir -p ~/.config/systemd/user
nano ~/.config/systemd/user/paimon.service
```

The service file can look something of such sorts
```ini
[Unit]
Description=Paimon Personal Event Orchestration Daemon
After=network-online.target

[Service]
Type=simple
WorkingDirectory=/home/flashgrey/paimon
ExecStart=/home/flashgrey/.local/bin/paimon
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
```

> Change the `WorkingDirectory` and `ExecStart` to wherever you have cloned and copied the binary file to

## 4. Finally
Refresh and enable paimon
```sh
systemctl --user daemon-reload
systemctl --user enable --now paimon.service
```

> Enabling will allow paimon to start up on every boot

## 5. Status checks
Check:
```sh
systemctl --user status paimon
```

And logs:
```sh
journalctl --user -u paimon -f
```

The last one is particularly nice to see what's up with paimon :)

# Roadmap

### V0.1
- [x] Weekly scheduler
- [x] Generic task/action system
- [x] Script execution
- [x] Online class automation
- [x] LMS login/navigation
- [ ] LMS attendance submission
- [ ] Improved logging

### Future
- [ ] Persistent task history
- [ ] Better failure/retry handling
- [ ] Database-backed configuration
- [ ] Multi-user support
- [ ] Secure credential storage
- [ ] Web interface
- [ ] Remote/server deployment
