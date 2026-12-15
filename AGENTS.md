# Agent Guidance

- `static/styles.css` is hand-written and served as is; there is no CSS build step.
- Link CSS and JS from templates as `/static/<file>{{ with assetVersion }}?v={{ . }}{{ end }}`: a URL carrying the current release's version is cached for a year, anything else is revalidated. Development builds have no version, so nothing is cached there.
- The CSP has no `'unsafe-inline'` for styles, so never use `style` attributes or `<style>` blocks; add a class instead.
- Every route is a read-only GET and there is no CSRF middleware. A future state-changing route (for example the contact form) must use POST, PUT, PATCH, or DELETE (never GET) and add its own origin protection, such as `http.NewCrossOriginProtection()`; forms need no token field.
- Keep portfolio content in `models/project.go` and follow the existing embedded-template pattern for new pages.
- After configuring the ignored `.env`, use `make run` for a one-shot local server or `make local` for live reload with `air`. Both export `.env`; the app itself reads only the process environment.
- Run `make check` before opening a PR (golangci-lint v2.16.0, which includes govet, with the gofmt and goimports formatters, race tests, and `go build ./cmd/bob`; same commands as `.github/workflows/pr-checks.yml`), `make vuln` (pinned govulncheck), `make js-check` (parse every `static/*.js` as a classic browser script), and `make js-test` (Nocturne tests). Both JavaScript targets need Node. Verify rendered routes when templates, middleware, or static assets change.
- The UI follows the Nocturne design system in `docs/design/nocturne/`: read its `README.md` before changing templates or styles. `static/styles.css` is the single source of the tokens and component styles (the component previews load it directly), so visual changes are made there only. When a token value changes, update its entry in `docs/design/nocturne/tokens.json` too.
- Site copy never uses em dashes.
- Project screenshots under `static/projects/<slug>/` are WebP (quality 90) and the `Path` in `models/project.go` points at the `.webp`. Capture new desktop screenshots at a 1280 by 900 viewport, not full page (some older captures predate this and keep their size until they are refreshed); device captures keep their native size. Encode with Chromium's canvas encoder (Playwright) or `cwebp -q 90`; do not add PNG screenshots.
