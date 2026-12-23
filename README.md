# BitOfBytes

BitOfBytes is the Go web application behind the BitOfBytes portfolio. It renders project pages on the server, serves embedded templates and static assets, and has no database or third-party API dependency.

## Requirements

- Docker 24+

## Build the image

The multi-stage Dockerfile builds the Go binary and copies the static assets:

```bash
docker build -f Docker/Dockerfile -t bitofbytes:local .
```

## Configure the application

The app reads its configuration only from the process environment; it does not load a `.env` file itself. Create the ignored `.env` file for local runs (`make run` and `make local` export it, and `--env-file` passes it to Docker):

```dotenv
SERVER_ADDRESS=:3000
CSRF_SECURE=false
LOG_LEVEL=info
LOG_FORMAT=text
```

Do not commit this file.

| Setting | Required | Purpose |
| --- | --- | --- |
| `SERVER_ADDRESS` | Yes | Listen address inside the container; use `:3000` |
| `CSRF_SECURE` | Yes | Set `false` for local HTTP and `true` behind production HTTPS; it only controls HSTS (the name is historical) |
| `LOG_LEVEL` | No | `debug`, `info`, `warn`, or `error` |
| `LOG_FORMAT` | No | `text` or `json`; defaults to `text` |
| `METRICS_ADDR` | No | Internal Prometheus listener address; defaults to `:9464`, `off` disables it |

## Run with Docker

```bash
docker run --rm --name bitofbytes \
  --env-file .env \
  -p 3000:3000 \
  bitofbytes:local
```

Open <http://localhost:3000>. Two probe endpoints follow the shared health contract:

- `/health` returns `200 ok` while the process is up. `/healthz` is the same handler and stays for the image's `HEALTHCHECK`.
- `/ready` reports whether dependencies are up. BitOfBytes has no database or mount, so it always returns `200 {"status":"ok"}`.

For production, terminate TLS at a reverse proxy, and set `CSRF_SECURE=true`.

### Prometheus metrics

`METRICS_ADDR` is trimmed and `off` is case-insensitive. Other values must be `host:port` with a numeric port from 0 to 65535 (IPv6 addresses need brackets). A malformed shape or port stops startup; the host itself is not validated, so a bad host surfaces as a logged, non-fatal listener bind failure. Keep the metrics port private and never publish it through Docker or the public proxy.

`GET /metrics` is served on a separate internal listener at `METRICS_ADDR` (default `:9464`), never on the public `SERVER_ADDRESS` listener, so public proxy routes cannot reach it. The image does not `EXPOSE` the port; scrape it over the internal network. A failure to bind is logged and the site keeps running; `METRICS_ADDR=off` turns the listener off. The code lives in `internal/metrics` and uses its own registry, not the global default.

| Series | Labels | Notes |
| --- | --- | --- |
| `http_requests_total` | `method`, `route`, `status` | Counter for every public request except `/health`, `/healthz`, `/ready` and `/metrics` |
| `http_request_duration_seconds` | `method`, `route`, `status` | Latency histogram with the same labels |
| `go_*`, `process_*` | | Go runtime and process collectors |

`route` uses the matched `http.ServeMux` pattern without its method. A missing project or static asset keeps the `/projects/{slug}` or `/static/` label even on a 404. The catch-all and requests without a matching pattern, including 405s, use `unmatched`. The home route uses `/{$}`. Raw paths and query strings stay out of the labels. Extension methods use `OTHER`.

### Project status

At startup and once a minute, the status checker polls each project's public `HealthURL`, up to four at a time. The `/status` page reads the latest in-memory snapshot. A project outage does not affect the portfolio's readiness. Checks that time out after five seconds count as failures. Shutting down cancels outstanding checks and preserves the last completed result.

Uptime reports the share of successful checks in the last 24 hours. It shows “Uptime collecting” until the checker has ten samples. A restart clears the samples and the last known failure.

## Development

Copy the template configuration:

```bash
cp .env.template .env
# Set SERVER_ADDRESS=:3000 and CSRF_SECURE=false.
make run
```

`make run` exports `.env` into the environment and starts `go run ./cmd/bob`. Values in `.env` override variables already set in your shell. Running `go run ./cmd/bob` directly does not read `.env`, so export the variables yourself in that case.

Both Make targets source `.env` as POSIX shell code. An error while loading the file prevents the app from starting. Use `NAME=value` assignments with no spaces around `=`. In the shell, quote values that contain whitespace or shell special characters. For example, `NAME='two words'` preserves the space.

Docker's `--env-file` is not a shell: it takes quotes literally, so `NAME='two words'` would reach the container with the quote characters included. To keep one `.env` working for both launch paths, write plain unquoted `NAME=value` lines with values that have no whitespace or shell special characters (every setting in the table above fits). Use the shell quoting only for `make run` and `make local`, and not with `--env-file`.

For live reload, install `air`, then run:

```bash
make local
```

`make local` loads `.env` each time Air launches the app. After editing `.env`, save a watched file, such as a Go source file, to trigger a rebuild and apply the new values.

Run the same checks as CI with (requires `golangci-lint` `v2.16.0` on `PATH`):

```bash
make check
```

That runs golangci-lint (linters including `govet`, plus gofmt and goimports formatting checks; `golangci-lint fmt` applies fixes), `go test -race`, and `go build ./cmd/bob`. Individual targets: `make lint` and `make test`.

CI also scans for reachable vulnerabilities with a pinned `govulncheck` (`GOVULNCHECK_VERSION` in the `Makefile`). Run the same check locally with `make vuln` (needs network access to fetch the tool and the vulnerability database).

`make js-check` parses every `static/*.js` file as a classic browser script without running it. This catches syntax errors, including top-level `return`, `import`, and `export` statements. Run the Nocturne tests with `make js-test`. Both targets need Node on `PATH`. CI uses Node 26.

The Docker CI job also runs Chromium against the built image. With the site running locally, run these commands from the repo root. The browser driver is a test-only dependency under `scripts/`.

```bash
npm ci --prefix scripts --ignore-scripts
scripts/node_modules/.bin/playwright-core install --only-shell chromium
node scripts/browser-smoke.mjs http://127.0.0.1:3000
```

Maintain portfolio content in `models/project.go`. Published projects need HTTPS repository, live site and health URLs. Projects can omit screenshots. Each supplied screenshot must reference an existing WebP under `static/projects/<slug>/`. Templates live under `templates/` and static assets under `static/`.

### SEO metadata

Each page renders its own title, description, canonical URL, Open Graph and Twitter tags, and optional JSON-LD from `views.Meta`, which the page data in `controllers/portfolio.go` embeds. Project pages take their metadata from `models.Project`. `/robots.txt` is `static/robots.txt`, and `/sitemap.xml` is generated from `models.Projects()` with each project's last update as `<lastmod>`. The canonical host is hardcoded to `https://bitofbytes.io` (`views.SiteURL`); no configuration is needed.

### Updates and Atom feed

Each project's `Updates` slice holds one to three `ProjectUpdate` entries, newest first. Use `Date(year, month, day)` for both `FirstCommitDate` and each update's `Date` (midnight UTC). For a refresh, prepend the new entry, or edit the existing `Note` for the same day. Keep the three most recent entries.

The server calls `models.UpdatesOf(projects)` once at startup. The HTML changelog and Atom feeds share these entries in newest-first order.

- `/updates` is the HTML changelog, linked from "See all updates" on the home page.
- `/feed.xml` is the same list as an Atom feed (`application/atom+xml`, cached for an hour). Each entry's ID is `tag:bitofbytes.io,<YYYY-MM-DD>:<slug>`, so keep at most one update per project per day. Every page advertises it with `<link rel="alternate">` and a footer "Subscribe" link.
- `/projects/{slug}/feed.xml` lists entries for one project. An unknown slug returns the 404 page. `/updates?project=<slug>` filters the HTML changelog the same way and shows a chip per project (an unknown slug is ignored). Each project page links both. All per-project feeds are listed in `/sitemap.xml`.

Adding an update in `models/project.go` updates both on the next deploy; there is no configuration.

## Analytics events

Umami page views load through `static/umami-loader.js` on `bitofbytes.io` only. Outbound intent is recorded with Umami's `data-umami-event` attributes on the links themselves, so no inline JavaScript is needed and the CSP is unchanged. There is no new configuration; the attributes are inert wherever the Umami script does not load.

| Event | Link | Properties |
| --- | --- | --- |
| `live-click` | Open live site on a project page | `project` (slug) |
| `repo-click` | View on GitHub on a project page | `project` (slug) |
| `screenshot-click` | Screenshot on a project page | `project` (slug) |
| `resume-click` | Resume PDF links | `location` (`header`, `menu`, `home-hero`) |
| `email-click` | `mailto:` link in the footer | `location` (`footer`) |

Add the same attributes to new outbound links to track them.

## License

BitOfBytes is available under the [MIT License](LICENSE).
