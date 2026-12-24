<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
    <img src=".github/assets/banner-light.svg" width="100%" alt="Palworld Starter: Start your Palworld server from a web page.">
  </picture>
</p>

<p align="center"><strong>Start your Palworld server from a web page.</strong></p>

<p align="center">
  <a href="https://github.com/arumes31/palworld-starter/actions/workflows/ci.yml"><img src="https://github.com/arumes31/palworld-starter/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <a href="https://github.com/arumes31/palworld-starter/actions/workflows/codeql.yml"><img src="https://github.com/arumes31/palworld-starter/actions/workflows/codeql.yml/badge.svg" alt="CodeQL status"></a>
  <a href="./go.mod"><img src="https://img.shields.io/github/go-mod/go-version/arumes31/palworld-starter" alt="Go version"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/arumes31/palworld-starter" alt="MIT license"></a>
</p>

A small Go web app that lets players start a Palworld server running in Docker, keeps it up while people play, and stops it again when the timer runs out. It also sends scheduled in-game broadcasts, triggers backups, caches a Discord invite, and has an optional admin dashboard.

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img src=".github/assets/how-it-works-light.svg" width="100%" alt="Open the start page; Start the managed server; Stop when the timer expires">
</picture>


1. A visitor opens the page and solves a captcha (plus Cloudflare Turnstile if you turn it on).
2. The app starts the game container through a locked-down Docker socket proxy and adds 12 hours to the timer (up to 48 hours).
3. While players are online, the app sends periodic status broadcasts in-game over the Palworld REST API.
4. When the timer runs out, the app stops the container. Anyone can extend the timer by solving another captcha.

## Features

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/features-dark.svg">
  <img src=".github/assets/features-light.svg" width="100%" alt="Start timer, Auto-stop, Optional admin UI, Discord invite, Broadcasts, Container backups">
</picture>


- **Timer and auto-stop**: counts down and stops the server container when the timer expires.
- **Captcha**: keeps bots from starting servers or extending them. Puzzles are maths problems in German or English, and copying the puzzle text is blocked.
- **Discord integration**: a Discord bot creates server invites, and the app caches and serves them.
- **In-game broadcasts**: periodic status updates to players who are online.
- **Backups**: triggers container-level backups automatically.
- **Multiple servers**: manage several Palworld containers from one page.
- **Admin GUI**: kick, ban, broadcast, save, start and stop, and scheduled reboots with countdowns.

## Quick start: Docker Compose (GHCR)

This app controls an **existing Palworld server container**; it does not
install the game server. Clone this repo and use the Linux Docker host that
runs the game container. Inspect the [hardened deployment guide](docs/server-operations.md#hardened-deployment)
before editing the managed container name or API settings.

```bash
printf 'DOCKER_GID=%s\n' "$(getent group docker | cut -d: -f3)" > .env
mkdir -p data && sudo chown -R 10001:10001 ./data
docker compose -f docker-compose.ghcr.yml up -d
```

The [deployment Compose file](docker-compose.ghcr.yml) pulls
`ghcr.io/arumes31/palworld-starter:main` (Linux amd64 and arm64). It runs
the app behind a scoped Docker socket proxy, so a single standalone
`docker run` does not replace this deployment.

Both bundled Compose files publish the app on `127.0.0.1:5000` only. Point
a host TLS reverse proxy at that address for public access. If the proxy
runs in Docker, attach it to the app's private network and use
`palworld-starter:5000`; remove the host port mapping if it is not needed.
Do not publish the backend port on all host interfaces. Set the managed
container name consistently in the app and socket proxy allowlist.

<details>
<summary>Local build and updates</summary>

- Build from your checkout: `docker compose -f docker-compose.yml up -d --build`.
- Back up `data/` before pulling the published image and rerunning Compose.
- For a reproducible installation, set `PALWORLD_STARTER_IMAGE` to a
  verified digest in `.env` instead of following the moving `:main` alias.

</details>

## Configuration

Set the following environment variables:

| Variable | Description | Default |
|---|---|---|
| `DOCKER_HOST` | URI of the Docker daemon socket | `unix:///var/run/docker.sock` |
| `DOCKER_CONTAINER_NAME` | Name of the container managing Palworld | `my_container` |
| `DISCORD_BOT_TOKEN` | Token for the Discord bot | *Optional* |
| `DISCORD_GUILD_ID` | Guild ID of your Discord Server | *Optional* |
| `DISCORD_CHANNEL_ID` | Channel ID for generating invites | *Optional* |
| `DISCORD_FALLBACK_URL` | Fallback invitation link | `https://discord.gg/XXXXXINVITENOTFOUNDXXXXXX` |
| `SERVER_ADDRESS` | Public game address shown on the page (IP:port) | `80.66.59.216:8211` |
| `REST_API_HOST` | Hostname/IP of the Palworld REST API | `host.docker.internal` |
| `REST_API_URL` | Full REST API base URL, e.g. `https://pal.example.com:8212` (overrides `REST_API_HOST`; `/v1/api` is appended when no path is given). HTTPS certificates are verified; add a private CA via `SSL_CERT_FILE` | *unset (http://`REST_API_HOST`:8212)* |
| `WEBSITE_URL` | Website URL used for in-game broadcasts | `https://pal.wowcraft.pw/` |
| `GOOGLE_SITE_VERIFICATION` | Google Search Console verification token | *Optional* |
| `BING_SITE_VERIFICATION` | Bing Webmaster Tools verification token | *Optional* |
| `YANDEX_SITE_VERIFICATION` | Yandex Webmaster verification token | *Optional* |
| `SERVERS` | Comma-separated server ids to enable multi-server mode | *unset (single server)* |
| `ADMIN_PASSWORD` | Palworld REST API admin password | *scraped from the game container's env* |
| `ADMIN_GUI_PASSWORD` | Global admin-GUI login password. Enables the admin GUI at `/admin` when set | *unset (admin GUI disabled)* |
| `SESSION_KEY` | Secret used to encrypt session cookies; set it so sessions survive restarts | *random per start* |
| `STOP_TOKEN` | High-entropy shared secret for `POST /stop` via `X-Stop-Token` (minimum 32 bytes; generate 32 random bytes, e.g. `openssl rand -hex 32`). The route refuses requests entirely without a suitable token, including loopback. Existing local callers must set and supply the token. This does not affect timed shutdown or the authenticated admin page. | *unset (route disabled)* |
| `ALLOWED_HOSTS` | Comma-separated hostnames the site is served under. When `WEBSITE_URL` is unset, canonical/sitemap URLs only use a request host from this list (else the first entry) | *unset (any Host header)* |
| `TRUST_PROXY_HEADERS` | Set to `true` behind a reverse proxy so rate limits use the client IP from `X-Forwarded-For` instead of the proxy's address, and canonical/sitemap URLs honour `X-Forwarded-Host`. Only enable behind a proxy that overwrites (not appends to or passes through) both `X-Forwarded-For` and `X-Forwarded-Host`, and make the app unreachable except through that proxy | `false` |
| `TURNSTILE_SITE_KEY` / `TURNSTILE_SECRET_KEY` | Enable [Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/) on the captcha pages; the token is verified server-side before a server is started or extended. Set both or neither | *unset (disabled)* |
| `COOKIE_SECURE` | `true` always marks the session cookie `Secure`, `false` never; unset sets it automatically for HTTPS requests (directly or via `X-Forwarded-Proto: https`) | *auto* |
| `STATE_DIR` | Directory where persistent server state, remaining timer, and admin revocations are stored | `/hostmem` |
| `DOCKER_GID` | Host Docker group ID for socket permissions in rootless/hardened proxy deployments | *unset* |

### Search Engine Optimization & Verification

- **Zero-Config Multi-domain SEO**: Sitemap URLs, `robots.txt` paths, and canonical `<link>` elements use `WEBSITE_URL` when set, otherwise the requesting host header. This ensures search engine crawlers index the correct domain (e.g., `freepalworld.wowcraft.pw`). In production set `WEBSITE_URL` or `ALLOWED_HOSTS` so a forged `Host` header cannot inject another domain (e.g. via a caching proxy).
- **Meta-Tag Verification**: Supply `GOOGLE_SITE_VERIFICATION`, `BING_SITE_VERIFICATION`, or `YANDEX_SITE_VERIFICATION` environment variables to automatically output verification tags into the landing page `<head>`.
- **File-Based Verification**: Place custom Search Console HTML/XML files (e.g., `google*.html`, `yandex_*.html`, `pinterest-*.html`, `BingSiteAuth.xml`) directly inside the `static/` folder. The application serves them directly at the root (e.g., `/google123456789.html`).

### Multiple Servers

Set `SERVERS` to a comma-separated list of server ids to manage several
Palworld containers from one page. Each server is configured with its own
variables (id uppercased, non-alphanumeric characters replaced by `_`):

| Variable | Description | Default |
|---|---|---|
| `SERVER_<ID>_CONTAINER` | Docker container name | the id |
| `SERVER_<ID>_NAME` | Display name on the website | the id |
| `SERVER_<ID>_ADDRESS` | Public game address (IP:port) | *empty* |
| `SERVER_<ID>_RESTHOST` | Hostname/IP of the Palworld REST API | `host.docker.internal` |
| `SERVER_<ID>_RESTPORT` | Host port of the container's Palworld REST API | `8212` |
| `SERVER_<ID>_RESTURL` | Full REST API base URL (http or https), overrides `RESTHOST`/`RESTPORT` | *unset* |
| `SERVER_<ID>_ADMIN_PASSWORD` | REST API admin password for this server | `ADMIN_PASSWORD` |
| `SERVER_<ID>_ADMIN_GUI_PASSWORD` | Seeds a per-server admin-GUI password granting access to this server only | *unset* |

Example:

```yaml
environment:
  SERVERS: "pal1,pal2"
  SERVER_PAL1_CONTAINER: "palworld-1"
  SERVER_PAL1_NAME: "Palworld Main"
  SERVER_PAL1_ADDRESS: "80.66.59.216:8211"
  SERVER_PAL1_RESTHOST: "palworld-1"
  SERVER_PAL1_RESTPORT: "8212"
  SERVER_PAL2_CONTAINER: "palworld-2"
  SERVER_PAL2_NAME: "Palworld Hardcore"
  SERVER_PAL2_ADDRESS: "80.66.59.216:8221"
  SERVER_PAL2_RESTHOST: "palworld-2"
  SERVER_PAL2_RESTPORT: "8222"
```

Each server keeps its own timer (`/hostmem/gamecontroller-<id>-time_remaining.json`),
tickers, backups and boot page; without `SERVERS` the legacy single-server
variables keep working unchanged.

---

## Documentation

- [Admin GUI and scheduled reboots](docs/server-operations.md#admin-gui)
- [Deployment security and game REST API](docs/server-operations.md#hardened-deployment)
- [Architecture and local development](docs/server-operations.md#architecture)
- [Testing and workflow](docs/server-operations.md#testing)

## Contributing

Issues and pull requests are welcome. Keep changes small, add a test for new
logic, and update this README when behaviour or configuration changes. Report
security problems privately through GitHub's
[security advisories](https://github.com/arumes31/palworld-starter/security/advisories/new)
instead of a public issue.

## License

[MIT](./LICENSE)


---

## Set Up a Discord Bot (One-Time)

1. Go to the **Discord Developer Portal**.
2. Create a new Application > Bot tab > Add Bot.
3. Under **Privileged Gateway Intents**, enable **Server Members Intent** (if needed).
4. Copy the **Bot Token** (keep it secret!).
5. In your Discord server: OAuth2 > URL Generator > Scopes: `bot` > Permissions: `Create Instant Invite` > Paste URL to invite bot to server.
6. Note your **Server ID** (Guild ID) and **Channel ID** (e.g., general channel: Right-click channel > Copy ID, with Developer Mode enabled in Discord settings).
