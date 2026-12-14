# Nidus

**A lightweight, self-hosted dashboard to monitor and manage your containers, VMs, and services from a single page.**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![CI](https://github.com/tdebuilt/Nidus-Dashboard/actions/workflows/test.yml/badge.svg)](https://github.com/tdebuilt/Nidus-Dashboard/actions/workflows/test.yml)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Docker](https://img.shields.io/badge/Docker-ghcr.io-2496ED?logo=docker&logoColor=white)](https://github.com/tdebuilt/Nidus-Dashboard/pkgs/container/nidus-dashboard)
[![Help Wanted: Translations](https://img.shields.io/badge/help%20wanted-translations-purple)](./docs/TRANSLATING.md)

Nidus does not only show your services, it acts on them: start, stop, restart and update containers, control
VMs, pause downloads, toggle DNS filtering. It is one Go binary with an SQLite file, about 30 to 70 MB of RAM,
camera streaming included. Nothing to install on the monitored hosts: it uses the APIs they already have.

*Nidus* is Latin for "nest". Website: [tdebuilt.github.io/Nidus-Dashboard](https://tdebuilt.github.io/Nidus-Dashboard/).

<p align="center">
  <img src="docs/demo.gif" alt="Nidus in use: dashboard, categories and widgets" width="700" />
</p>

| Dashboard | Downloads |
|:---:|:---:|
| <img src="docs/screenshots/dashboard.png" alt="Dashboard" width="400" /> | <img src="docs/screenshots/download.png" alt="Downloads" width="400" /> |
| **Edit mode** | **Settings** |
| <img src="docs/screenshots/edit-mode.png" alt="Edit mode" width="400" /> | <img src="docs/screenshots/settings.png" alt="Settings" width="400" /> |

<p align="center">
  <img src="docs/screenshots/mobile.png" alt="Dashboard on a phone" width="200" />
  <img src="docs/screenshots/mobile-sidebar.png" alt="Categories on a phone" width="200" />
</p>

## Install

### Docker

```bash
docker run -d --name nidus -p 3777:3777 -v nidus-data:/data --restart unless-stopped \
  ghcr.io/tdebuilt/nidus-dashboard:latest
```

Open `http://<host>:3777`: the setup wizard creates your account and connects your services. The image is built
for `linux/amd64`. The `/data` volume holds the database and the encryption keys: back it up.

To build the image yourself instead:

```bash
git clone https://github.com/tdebuilt/Nidus-Dashboard.git
cd Nidus-Dashboard
docker compose up -d --build
```

### Without Docker

The [latest release](https://github.com/tdebuilt/Nidus-Dashboard/releases/latest) has, for each system:

| | Server (single binary) | Desktop app |
|---|---|---|
| **Linux** | `nidus-x86_64-unknown-linux-gnu` | `.deb`, `.rpm`, `.AppImage` |
| **macOS** | `nidus-aarch64-apple-darwin`, `nidus-x86_64-apple-darwin` | `.dmg` |
| **Windows** | `nidus-x86_64-pc-windows-msvc.exe` | `.msi`, `.exe` |

Environment variables, ports, `config.yaml` and reverse proxy: see the
[deployment guide](./docs/DEPLOYMENT.md).

## Features

- **Layout**: categories as tabs, 12-column grid with drag and drop, edit lock, kiosk mode, keyboard shortcuts.
- **Looks**: dark, light, Nord and Dracula themes, accent colours and custom CSS.
- **Every screen**: desktop, tablet, phone (installable as a PWA) and TV.
- **Users**: admin, editor and viewer roles, invitations, optional two-factor sign-in (TOTP).
- **Alerts**: Gotify, ntfy or Apprise when a container or a service goes down; incoming webhooks.
- **Backup**: encrypted export and import of the configuration, or YAML.
- **11 languages**, Arabic (right to left) included. [Help translate](./docs/TRANSLATING.md).

## Integrations

| Module | Connection | Features |
|---|---|---|
| **Docker** | Portainer API (CE + EE) | Stacks & containers: start/stop/restart/update, CPU & RAM stats |
| **Proxmox** | Proxmox API (token auth) | VMs/LXCs: status, metrics, start/stop |
| **Home Assistant** | HA REST + WebSocket API | Any entity as widget with real-time actions |
| **AdGuard** | AdGuard Home API | Query stats, toggle filtering |
| **Pi-hole** | Pi-hole API | DNS stats, blocked queries, toggle filtering |
| **JDownloader** | MyJDownloader API | Add links, manage queue |
| **Transmission** | Transmission RPC API | Add torrents, pause/resume |
| **qBittorrent** | qBittorrent Web API | Add torrents, pause/resume, search, sort, paginate |
| **Plex** | Plex API | Active sessions, now playing |
| **Jellyfin** | Jellyfin API | Active sessions, now playing |
| **Sonarr / Radarr** | *arr API | Calendar, download queue, status |
| **Lidarr / Prowlarr** | *arr API | Music library, indexer status |
| **Uptime Kuma** | Uptime Kuma API | Monitor status, uptime %, latency |
| **Reolink** | RTSP via embedded go2rtc | Live camera streams (WebRTC) |
| **Grafana** | Grafana API | Embed panels, dashboard picker |
| **Weather** | OpenWeatherMap API | Current + 5-day forecast |
| **Calendar** | iCalendar (ICS) | Upcoming events from any ICS URL |
| **RSS** | RSS/Atom feeds | Aggregated article list |
| **System** | Linux /proc | Host CPU, RAM, disk, uptime |
| **Finance** | Market data API | Stock ticker, price tracking |
| **App links** | HTTP | Bookmarks with health checks and favicons |
| **SSH terminal** | SSH via WebSocket | Interactive terminal, command snippets (editors and admins) |

Everything is set up from the interface, in the setup wizard or in the settings.

## Documentation

- [Deployment guide](./docs/DEPLOYMENT.md): Docker, binary, desktop, settings
- [Configuration reference](./docs/CONFIG_YAML.md): the YAML format
- [API examples](./docs/EXAMPLES.md); Swagger UI at `/api/docs/` with `NIDUS_ENABLE_DOCS=true`
- [Full specification](./SPEC.md), [roadmap](./ROADMAP.md) and [changelog](./CHANGELOG.md)

## Development

```bash
make dev                # Run Go backend + Svelte dev server (hot reload)
make test               # Run all tests (backend + frontend)
make test-backend       # Go tests only
make test-frontend      # Vitest only
make test-e2e           # Playwright E2E tests (builds app first)
make test-e2e-headed    # E2E tests with visible browser
make lint               # Run all linters (Go + frontend)
make build              # Production build (Svelte → embed → Go binary)
make docker             # Build and run via Docker Compose
make desktop-dev        # Run Tauri desktop app in dev mode
make setup              # Configure git hooks
```

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [SECURITY.md](./SECURITY.md).

## License

[MIT](./LICENSE). More from the same author: [github.com/tdebuilt](https://github.com/tdebuilt).
