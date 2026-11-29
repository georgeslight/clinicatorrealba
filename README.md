# Clínica Torrealba

Marketing site for Clínica Torrealba — a dental and aesthetic-medicine clinic with two
locations in Santiago, Chile. Server-rendered Go + Templ, no database, no API keys.

## Stack

| Layer | Technology |
|-------|------------|
| Language | Go 1.25 |
| Templating | [Templ](https://templ.guide/) — type-safe HTML compiled to Go |
| Styling | Tailwind CSS v4 (CLI) |
| Interactivity | Alpine.js 3.15.12, vendored at `public/js/alpine-3.15.12.min.js` |
| Page bootstrapping | `public/js/boot.js` — theme, reveal-on-scroll, autoplay retry |
| Dev reload | Air |
| Deployment | Fly.io (`gru` / São Paulo, 256 MB) |
| CI/CD | Forgejo Workflows |
| Build env | Nix dev shell (Go, Templ, Air, Tailwind CLI, flyctl) |

Content lives in Go structs under `internal/model/`. The only runtime data is fetched
from third parties (see [External services](#external-services)).

## Architecture

```
.
├── cmd/
│   ├── main.go              # routing, security headers, canonical redirect, gzip,
│   │                        # reviews proxy, /health
│   └── main_test.go         # redirect/host, health-check and CSP header tests
├── internal/
│   ├── model/               # page content: home, team, specialities, partners,
│   │                        # convenios, sedes, pagemeta, per-service data
│   └── videos/feed.go       # YouTube Atom feed: fetch, parse, cache, course order
├── views/
│   ├── layouts/
│   │   ├── BaseLayout.templ     # <head> (meta, JSON-LD, preloads), navbar, footer
│   │   ├── ServiceLayout.templ  # service page wrapper + Sedes block
│   │   ├── assets.go            # inlines styles.css, fingerprints boot.js
│   │   └── csp_test.go          # fails on inline <script> or on*= handlers
│   ├── pages/                   # HomePage, NotFound, servicios/* (one per specialty)
│   └── components/              # Hero, Navbar, Footer, sliders, Sedes, Reviews, …
├── public/                      # served at /public, 7-day immutable cache
│   ├── assets/ fonts/ team/ ... # images and woff2
│   ├── js/                      # boot.js + vendored Alpine
│   └── google5fd4cc9c68ef5167.html  # Google Search Console verification
├── static/                      # served at /static, 1-year immutable cache
│   ├── css/input.css            # Tailwind source, theme, reveal/view-transition CSS
│   ├── css/styles.css           # generated, gitignored
│   └── robots.txt, sitemap.xml, manifest.json
├── scripts/
│   ├── resize-heroes.sh         # regenerates 480w/768w hero variants (ffmpeg)
│   └── lighthouse-budget.sh     # performance budget against a running server
├── Makefile                     # templ / css / build / serve / watch / deploy
├── flake.nix                    # dev shell and reproducible Docker image
├── fly.toml                     # Fly app config (port 3000, gru, 256 MB)
└── .forgejo/workflows/deploy.yml
```

Generated and gitignored: `*_templ.go` and `static/css/styles.css`. A fresh clone
needs `make templ css` (or `make serve`) before `go build` or `go run` works.

## Routes

| Route | What |
|-------|------|
| `/` | Home: hero carousel, A-Línea sections, team, specialities, partners, sedes + map, reviews |
| `/ubicacion` | `301` → `/#sedes` |
| `/servicios/cirugia-oral` | Oral surgery |
| `/servicios/ortodoncia` | Orthodontics |
| `/servicios/ortodoncia/a-linea` | A-Línea Academy video feed |
| `/servicios/medicina-estetica` | Aesthetic medicine |
| `/servicios/endodoncia` | Endodontics |
| `/servicios/rehabilitacion-oral` | Oral rehabilitation |
| `/servicios/implantalogia-periodoncia` | Implants & periodontics |
| `/api/reviews` | JSON proxy for the Featurable reviews widget |
| `/health` | `ok`; exempt from the canonical redirect so Fly's checker passes |
| `/sitemap.xml`, `/robots.txt`, `/manifest.json` | SEO/manifest files from `static/` |
| `/public/*`, `/static/*` | Assets with long-lived cache headers |
| `/google5fd4cc9c68ef5167.html` | Google site-verification file |

Any other path renders the 404 page with a real `404` status.

## External services

### Google Maps — keyless iframe embed

`internal/model/sedes.go` holds one `Sede` per clinic with two URLs: a
`DirectionsURL` deep link (`maps/dir//…`) used by the "Cómo llegar" cards and a
`MapEmbedURL` (`maps?q=…&output=embed`). `views/components/Sedes.templ` puts the
embed URLs in Alpine state and binds a single iframe to `maps[active]`, so only the
selected sede's map is requested. The iframe is lazy-loaded and a `<noscript>` list
of directions links covers JS-off.

There is no Maps JavaScript API, no API key, and no Google SDK in `go.mod`.

### Reviews — Featurable proxy

`/api/reviews` fetches `https://featurable.com/api/v2/widgets/<widgetID>` (widget ID
in `cmd/main.go`), serves the body unchanged, and caches it for one hour behind a
mutex. Requests have a 5 s timeout and the body is capped at 1 MiB. On upstream
failure the endpoint returns `502` and the client falls back to a "Ver en Google"
link. The "Escribe una reseña" link uses a hardcoded Google Place ID in
`views/components/Reviews.templ`.

### A-Línea videos — YouTube Atom feed

`internal/videos/feed.go` fetches
`https://www.youtube.com/feeds/videos.xml?channel_id=…` with a 5 s timeout and a
1 h cache. A failed refresh serves the last good result. Titles matching
`Módulo N` are sorted by module number and everything else newest-first, because
the channel was uploaded out of order. The page lazily swaps a thumbnail for a
`youtube-nocookie.com` player on click.

No environment variables or secrets are required; all configuration is constants in
the repo.

## Development

```bash
nix develop     # Go, Templ, Air, Tailwind CLI, flyctl, watchers
make help
make serve      # generate templ + CSS, then go run ./cmd/main.go on :3000
make watch      # Tailwind --watch plus Air live reload
```

`make templ` runs the Templ version pinned in `go.mod` via `go run`, not whatever
`templ` happens to be on `PATH`. `make css` calls the `tailwindcss` binary and
writes the minified `static/css/styles.css`.

The home page's reviews fetch and the A-Línea feed both require network access; the
rest of the site renders offline.

## Tests

```bash
go test ./...
```

- `cmd/main_test.go` — canonical host matching, 301 behaviour, `/health` and
  loopback exemptions, and the CSP header contents.
- `views/layouts/csp_test.go` — renders the home page and fails if an inline
  `<script>` or an `on*=` handler is reintroduced.
- `internal/videos` — Atom parsing and `Módulo` course ordering.

Scripts:

- `./scripts/lighthouse-budget.sh [url] [min-score]` — defaults to
  `http://localhost:3000/` and `0.98`. Needs a running server, uses `CHROME_PATH`
  or a Chromium build from Nix, and exits non-zero below the budget.
- `./scripts/resize-heroes.sh` — regenerates the 480w/768w hero variants from the
  source `.webp` files; needs ffmpeg with libwebp.

## Build

```bash
make build    # build/main (templ + css + go build)
make deploy   # build/clinicatorrealba, linux/amd64, -ldflags="-s -w"
```

The production sequence is:

1. `templ generate` — compiles `.templ` → `.go`
2. `tailwindcss -i static/css/input.css -o static/css/styles.css --minify`
3. `go build` — single static binary

`nix build` performs the same steps with `CGO_ENABLED=0` and copies `static/` and
`public/` into `$out/`. `nix build .#dockerImage` builds the layered image CI pushes,
with `WorkingDir` set to `$out`.

Both paths need `static/` and `public/` present at runtime: the server reads
relative paths from the working directory (`./static`, `./public`,
`./static/css/styles.css`).

## Deployment

Push to `main` runs `.forgejo/workflows/deploy.yml` on a NixOS runner:

1. **check** — `nix flake check`
2. **containerize** — `nix build .#dockerImage`, then `skopeo copy` the archive to
   `registry.fly.io/clinicatorrealba:${{ github.sha }}`
3. **deploy** — `flyctl deploy -i <that image>`

The workflow only triggers on `main`; pushes to other branches run nothing. There is
no Dockerfile — the image comes from `flake.nix`.

Manual redeploy of an already-built image:

```bash
fly deploy -i registry.fly.io/clinicatorrealba:<tag>
```

Fly config (`fly.toml`): app `clinicatorrealba`, region `gru`, 256 MB shared CPU,
internal port 3000, `force_https = true`, health check `GET /health` every 30 s.
`auto_stop_machines = 'stop'` and `auto_start_machines = true` are set, but
`min_machines_running = 1` keeps one machine warm, so the app does **not** scale to
zero and avoids cold-start TTFB.

### Custom domains

Neither the app nor the workflow configures domains — they are Fly-side state, so a
redeploy will never fix a broken domain. The canonical origin is
`https://clinicatorrealba.cl`; everything else 301s to it.

```bash
fly certs list -a clinicatorrealba   # each hostname must be "Issued"
fly ips list   -a clinicatorrealba   # the A/AAAA the DNS must point at
```

The apex needs A + AAAA records (`.cl` cannot CNAME an apex). `www` needs its own
certificate, otherwise TLS fails for that name while `*.fly.dev` keeps working.

## Security

Every response passes through `securityHeaders(canonicalRedirect(gzipMiddleware(mux)))`
in `cmd/main.go`, which sets:

- `Content-Security-Policy` (enforcing — see below)
- `X-Frame-Options: SAMEORIGIN`
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Permissions-Policy` — camera, microphone and geolocation denied
- `Strict-Transport-Security: max-age=31536000; includeSubDomains`
- `Vary: Accept-Encoding`

The canonical redirect sends `www.clinicatorrealba.cl`, `clinicatorrealba.fly.dev`
and plain HTTP to `https://clinicatorrealba.cl`. The target is built from the
`canonicalHost` constant and never from `r.Host`, so a spoofed header cannot turn it
into an open redirect. `/health` is exempt because Fly's checker speaks plain HTTP,
and loopback (`localhost`, `127.0.0.1`, `::1`) is exempt when the request did not
come through the edge proxy, so `make serve` works while production still
canonicalizes everything.

Gzip is applied to HTML/CSS/JS when the client accepts it. Images, fonts and video
are passed through unchanged so byte-range requests keep working.

### Content Security Policy

The policy is enforcing. `script-src` is `'self' 'unsafe-eval'`: Alpine resolves
`x-data`/`x-on` expressions through `new Function`, so `'unsafe-eval'` is not
removable without replacing Alpine with its CSP build. Scripts have no
`'unsafe-inline'`: the theme bootstrap lives in `public/js/boot.js`, and the toggle
uses a delegated `[data-theme-toggle]` listener instead of `onclick`.

`style-src` allows `'unsafe-inline'` because the generated stylesheet is inlined in
`<head>` at boot and the sliders set `style=` attributes for their geometry.

The only allowed third-party origins: `lh3.googleusercontent.com` (review
avatars), `*.ytimg.com` (video thumbnails), `www.google.com` (the maps embed) and
`www.youtube-nocookie.com` (the A-Línea player).

### Caching

`/static` is cached for 1 year (immutable) and `/public` for 7 days (immutable).
`styles.css` is content-hashed and inlined; its fallback `<link>` carries
`?v=<hash>`. `boot.js` carries `?v=<hash>` so a deploy reaches returning visitors
before the 7-day window expires.

## SEO

- JSON-LD `Dentist` schema: both locations, opening hours, specialties, social profiles
- Open Graph + Twitter Card tags, per-page title/description/canonical
- `sitemap.xml` (all 8 indexable URLs), `robots.txt`, `manifest.json`
- Facebook domain-verification meta tag and the Google verification file
- Per-page preload of the LCP image and above-the-fold fonts; hero images ship
  480w/768w srcsets
- Unknown paths return the 404 page with status `404`

## Performance and accessibility

- The stylesheet is fingerprinted and inlined to remove the render-blocking request.
- Reveal-on-scroll only hides sections after JS confirms `IntersectionObserver` and
  no reduced-motion preference; without JS everything stays visible.
- View Transitions cross-fade navigations in supporting browsers; Firefox skips them.
- Muted autoplay retries on the first user gesture for browsers that refuse it, and
  never overrides a pause.
- `scripts/lighthouse-budget.sh` guards the performance score against regressions.
