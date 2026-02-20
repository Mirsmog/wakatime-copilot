# wakatime-copilot

WakaTime file watcher for GitHub Copilot CLI. Automatically tracks coding activity while you work with Copilot — no per-project setup needed.

## How It Works

```
you type: copilot
  → wakatime-copilot watch /repo starts in background
  → real copilot CLI runs
  → fsnotify watches all files in repo
  → on every file write → heartbeat to WakaTime
  → when copilot exits → watcher stops
```

## Prerequisites

- [WakaTime account](https://wakatime.com) + API key in `~/.wakatime.cfg`
- `wakatime-cli` installed (`sudo pacman -S wakatime` on Arch)
- Go 1.21+

## Install

```bash
git clone https://github.com/Mirsmog/wakatime-copilot
cd wakatime-copilot
make setup
source ~/.bashrc
```

That's it. Just use `copilot` as usual — tracking happens automatically.

## What Gets Tracked

| Field | Value |
|-------|-------|
| entity | Full path to the modified file |
| project | Git repository name |
| language | Detected from file extension (40+ languages) |
| lines | Line count of the file |
| is_write | true on save/create |

## Uninstall

```bash
make uninstall
```
