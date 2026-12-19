<p align="center">
  <img src="./assets/readme/hero.svg" width="100%" alt="Palworld Server Control: players start the server from a web page, and it stops itself when idle">
</p>

<p align="center">
  <a href="https://github.com/arumes31/palworld-starter/actions/workflows/ci.yml"><img src="https://github.com/arumes31/palworld-starter/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
  <a href="https://github.com/arumes31/palworld-starter/actions/workflows/codeql.yml"><img src="https://github.com/arumes31/palworld-starter/actions/workflows/codeql.yml/badge.svg" alt="CodeQL status"></a>
  <a href="./go.mod"><img src="https://img.shields.io/github/go-mod/go-version/arumes31/palworld-starter" alt="Go version"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/arumes31/palworld-starter" alt="MIT license"></a>
</p>

A small Go web app that lets players start a Palworld server running in Docker, keeps it up while people play, and stops it again when the timer runs out. It also sends scheduled in-game broadcasts, triggers backups, caches a Discord invite, and has an optional admin dashboard.

## How it works

1. A visitor opens the page and solves a captcha (plus Cloudflare Turnstile if you turn it on).
2. The app starts the game container through a locked-down Docker socket proxy and adds 12 hours to the timer (up to 48 hours).
3. While players are online, the app sends periodic status broadcasts in-game over the Palworld REST API.
4. When the timer runs out, the app stops the container. Anyone can extend the timer by solving another captcha.

## Features

- **Timer and auto-stop**: counts down and stops the server container when the timer expires.
- **Captcha**: keeps bots from starting servers or extending them. Puzzles are maths problems in German or English, and copying the puzzle text is blocked.
- **Discord integration**: a Discord bot creates server invites, and the app caches and serves them.
- **In-game broadcasts**: periodic status updates to players who are online.
- **Backups**: triggers container-level backups automatically.
- **Multiple servers**: manage several Palworld containers from one page.
- **Admin GUI**: kick, ban, broadcast, save, start and stop, and scheduled reboots with countdowns.

## Quick start

The bundled compose file runs the published image behind a Docker socket proxy (see [Hardened deployment](#hardened-deployment)):

```bash
echo "DOCKER_GID=$(getent group docker | cut -d: -f3)" > .env
mkdir -p data && sudo chown -R 10001:10001 ./data
docker compose -f docker-compose.ghcr.yml up -d
```

Both bundled Compose files publish the app on `127.0.0.1:5000` only. Point a host TLS reverse proxy at that address for public access. If the proxy runs in Docker, attach it to the app's private network and use `palworld-starter:5000`; remove the host port mapping if it is not needed. Do not publish the backend port on all host interfaces. Edit the `environment:` block for your game container, then see [Configuration](#configuration).

---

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
| `STOP_TOKEN` | Shared secret for `POST /stop` via the `X-Stop-Token` header (set it whenever a reverse proxy runs in front of the app). Without it, only a loopback peer sending no `X-Forwarded-For`/`X-Real-IP`/`Forwarded` header is accepted; this is a best-effort check, not proof the caller is local, since a proxy that strips those headers is indistinguishable | *unset (loopback peer without forwarding headers)* |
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

## Admin GUI

Set `ADMIN_GUI_PASSWORD` to enable an authenticated admin dashboard at **`/admin`**.
Without it the admin routes are not registered at all (they return 404).

### Access model

- The **global password** (`ADMIN_GUI_PASSWORD`) grants access to every managed
  server.
- Each server can additionally have its own **server-only password** that grants
  admin access to that one server. Global admins set these from the dashboard
  (*Server-only password* card), or you can seed them from the environment with
  `SERVER_<ID>_ADMIN_GUI_PASSWORD`. Per-server passwords are stored as salted
  PBKDF2-HMAC-SHA256 hashes in `admin.json` in the state directory (hashes from
  older versions are upgraded automatically on the next successful login).
- Passwords must be at least **12 characters**. Shorter per-server passwords are
  rejected in the dashboard; a shorter `ADMIN_GUI_PASSWORD` or seeded password
  still works for now but logs a warning at startup — please change it.

Login is a single password field: the app resolves it to the matching scope.
Repeated failed logins lock out the client IP with exponential backoff (5 free
attempts, then 1 minute doubling up to 1 hour), with an additional global limit
across all clients. Sessions are the same encrypted cookies used elsewhere and
last 8 hours; logging out (a CSRF-protected POST) revokes the session
server-side. Revocations are stored in `STATE_DIR/admin-revoked.json` until the
session would have expired, so a copied cookie stays dead across restarts even
with a fixed `SESSION_KEY`; the app refuses to start with the admin GUI enabled
if that file cannot be written. All admin actions are CSRF-protected.

**Use the admin GUI only over HTTPS** (a TLS reverse proxy in front of port
5000). The session cookie is `HttpOnly` and `SameSite=Lax`, and is marked
`Secure` automatically for HTTPS requests (see `COOKIE_SECURE`). Behind a proxy,
set `TRUST_PROXY_HEADERS=true` so login rate limits apply per client.

### Actions per server

- **Announce** – broadcast a message to online players.
- **Kick / Ban** – one click on a live player (uses the REST API user id),
  plus an **Unban by user id** field.
- **Save world**, **Start**, **Stop**.
- **Reboot now** – graceful restart with a choice of announcement lead time.
- **Cancel reboot** – abort an in-progress reboot.

### Scheduled reboots

Add **daily** (at `HH:MM`) or **one-time** (at a specific date/time) reboots per
server. Each schedule has an announcement lead time (default 10 minutes). Times
are interpreted in the container's local timezone — set the `TZ` environment
variable to control it (defaults to UTC).

Before a reboot, players are warned in-game on this cadence, counting down to the
restart:

- every **minute** while more than a minute remains (10, 9, … 1 min),
- every **10 seconds** under a minute (50s, 40s, 30s),
- every **second** under 30 seconds (30, 29, … 1s).

Announcements are only sent while players are online; an empty (or auto-paused)
server is restarted immediately without a countdown. A freshly rebooted server is
kept alive for at least an hour so the idle timer does not stop it again right
away.

---

## Hardened deployment

The bundled compose files (`docker-compose.yml`, `docker-compose.ghcr.yml`) do
not mount the Docker socket into the app. Instead:

- A [socket proxy](https://github.com/wollomatic/socket-proxy) holds the socket
  (read-only) and only forwards the calls the app needs: container
  inspect/logs/start/stop/exec and exec start/inspect. Container creation,
  image pulls and everything else are refused. Set `DOCKER_GID` to the docker
  group id of the host (`getent group docker | cut -d: -f3`), e.g. in a `.env`
  file next to the compose file.
- The app runs as the unprivileged user `10001:10001` with a read-only root
  filesystem, all capabilities dropped and `no-new-privileges`. Make the data
  directory writable for it once: `sudo chown -R 10001:10001 ./data`.
- Pin the image to a specific build (`:sha-<commit>` or a digest) rather than
  `:latest`.

If the proxy denies a call your setup needs, start it with `-loglevel=debug` to
see the request. The image itself still runs as root by default so older
deployments that mount `/var/run/docker.sock` directly keep working; that setup
is deprecated because socket access equals root on the host.

### Captcha protection

Each captcha is stored server-side and can be answered exactly once — a wrong
answer consumes it, and a solved cookie cannot be replayed. Repeated wrong
answers lock the client IP out with backoff. Captcha solves extend the timer by
12 hours up to a maximum of 48 hours remaining.

The number images are randomly distorted on every request (dot size, shear,
jitter, colour and overdrawn clutter), which makes scripted reading harder but
cannot rule it out. Two further layers limit automation:

- Each client IP may open 60 captcha pages in a row; after that it is locked
  out for 30 seconds, doubling up to 10 minutes. The count is forgotten once
  the client has paused for a minute after its lockout ended.
  This keeps one client from flooding the store of pending captchas.
- Each client IP may make 6 successful starts/extensions before it is locked out
  (30 minutes, doubling up to 6 hours; forgotten after an idle hour that starts when the lockout ends). Behind a
  reverse proxy set `TRUST_PROXY_HEADERS=true`, otherwise all visitors share
  the proxy's address.
- For real bot protection set `TURNSTILE_SITE_KEY` and `TURNSTILE_SECRET_KEY`.
  The widget appears below the puzzle and its token is checked against
  Cloudflare before the action runs; the Content-Security-Policy then allows
  `challenges.cloudflare.com`.

### Browser security

Every response carries `X-Frame-Options: DENY`, `X-Content-Type-Options:
nosniff`, `Referrer-Policy: same-origin` and a Content-Security-Policy. Over
HTTPS (directly or via `X-Forwarded-Proto: https`) it also carries
`Strict-Transport-Security` for one year.

- **Scripts**: the policy has no `'unsafe-inline'` for scripts. Each page gets
  a fresh random nonce and only the page's own inline scripts carry it, so
  injected markup cannot run script. Inline `style` attributes are still
  allowed.
- **No third-party requests**: fonts (Inter, Sora, SIL Open Font License) are
  served from `static/fonts/`. The only external origin a page can load is
  `challenges.cloudflare.com`, and only when Turnstile is enabled.
- **Sessions**: the session cookie is AES-256-GCM encrypted. Set `SESSION_KEY`
  to a long random value (`openssl rand -hex 32`); a key under 32 characters
  logs a warning. The CSRF token is replaced on admin login.
- **Admin messages**: dashboard notices and errors travel in the session
  cookie, not the URL, so a crafted link cannot put text into the banner.
  Connection errors to the game API are logged in full and shown to the admin
  without the internal address.
- **Static files**: `/static/` serves files only; directory listings return 404.

### Game REST API

The Palworld REST API uses HTTP Basic auth, so the admin password travels in
cleartext over plain HTTP. Keep that hop on a private network (the default
compose setup talks container-to-container), or point `REST_API_URL` /
`SERVER_<ID>_RESTURL` at an `https://` endpoint, e.g. a TLS proxy in front of
the game server. A plain-HTTP URL to a public host logs a warning at startup.
REST redirects are never followed, so a tampered response cannot redirect the
credentials or a POST elsewhere.

The bundled socket-proxy rules only allow container calls for
`palworld-server`. If your game containers have other names (e.g. multiple
servers), edit the `-allowGET` / `-allowPOST` rules to list them, e.g.
`containers/(palworld-server-1|palworld-server-2)/(json|logs)`.

---

## Architecture

```mermaid
flowchart LR
    V[Visitor / admin] -->|HTTPS| P[TLS reverse proxy]
    P --> A[palworld-starter :5000]
    A -->|inspect, logs, start, stop, exec| S[Docker socket proxy]
    S --> D[(Docker daemon)]
    D --> G[Palworld container]
    A -->|REST API, Basic auth| G
    A --> F[(STATE_DIR: timers, admin.json, revocations)]
    A -.->|optional| T[Cloudflare Turnstile]
    A -.->|optional| C[Discord API]
```

One Go process serves the pages and runs the background tickers (timer,
player-based extension, broadcasts, backups, scheduled reboots). It keeps no
database: state is a few JSON files in `STATE_DIR`, written atomically.

### Technology stack

| Part | Technology |
|---|---|
| Language | Go 1.27.5, standard library `net/http` and `html/template` |
| Docker access | `github.com/moby/moby/client` v0.6.3 |
| Frontend | Server-rendered HTML, plain CSS and JavaScript, no build step |
| Image | Multi-stage build on `alpine:3.24`, static binary |
| CI | GitHub Actions: golangci-lint, gosec, govulncheck, CodeQL, gitleaks, dependency review |

### Project structure

```text
main.go              configuration, tickers, HTTP server
internal/web/        routes, sessions, CSRF, rate limits, security headers, admin GUI
internal/game/       Docker container control and Palworld REST API client
internal/admin/      admin passwords, scopes, reboot schedules
internal/captcha/    puzzle generation and number images
internal/discord/    cached Discord invite
internal/state/      persisted remaining time
templates/           HTML pages (base.html plus one file per page)
static/              CSS, JavaScript, fonts, images
```

## Development


### Prerequisites
- Go 1.27.5+ installed on your host (`go.mod` and the Docker build both use Go 1.27.5).
- Docker running and accessible (via `DOCKER_HOST` or standard socket).

### Run Locally
```bash
go run .
```

### Run Tests
```bash
go test -v ./...
```

### Build Binary
```bash
go build -o palworld-starter .
```

### Workflow and coding standards

- Work on a branch and open a pull request against `main`; `main` is never
  committed to directly. CI must be green before a merge.
- Run `make lint` (golangci-lint), `make security` (gosec, govulncheck) and
  `make test` before pushing. `make deps` checks that `go.mod` is tidy.
- Keep to the standard library where it is enough, and serve all assets from
  `static/` instead of a CDN.
- Inline `<script>` blocks need `nonce="{{ .CspNonce }}"`. Do not add inline
  event handlers (`onclick=...`); the Content-Security-Policy blocks them.
- Every state-changing route is a POST that checks the CSRF token with
  `checkCsrf`.

### Testing

Tests are plain `go test` with `net/http/httptest`; there is no test framework
or mock library. Handler tests live next to the code in `internal/web/`
(`security_test.go` and `hardening_test.go` cover the security behaviour).
Add a test for every change to authentication, rate limits or headers.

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
