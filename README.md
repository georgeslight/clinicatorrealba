# Clínica Torrealba

Marketing website for Clínica Torrealba — a dental and aesthetic medicine clinic with two locations in Santiago, Chile.

## Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.25 |
| Templating | [Templ](https://templ.guide/) — type-safe HTML |
| Styling | Tailwind CSS v4 |
| Interactivity | Alpine.js (CDN) |
| Dev reload | Air |
| CSS build | Bun + Tailwind CLI |
| Deployment | Fly.io (São Paulo region) |
| CI/CD | Forgejo Workflows |
| Build env | Nix |

No database. Content lives in Go structs under `internal/model/`.

## Architecture

```
.
├── cmd/
│   └── main.go              # HTTP server, routing, security headers, SEO files
├── internal/
│   └── model/               # Page content as Go structs
│       ├── pagemeta.go      # SEO metadata per page
│       ├── home.go          # Home page data aggregation
│       ├── team.go          # Dentist profiles
│       ├── specialities.go  # Service descriptions
│       ├── partners.go      # Partner logos
│       ├── convenios.go     # Insurance agreements
│       ├── clinicImages.go  # Hero carousel images
│       └── *.go             # Per-service content models
├── views/
│   ├── layouts/
│   │   ├── BaseLayout.templ    # Master layout (head, navbar, footer, JSON-LD)
│   │   └── ServiceLayout.templ # Wrapper for service pages
│   ├── pages/
│   │   ├── HomePage.templ
│   │   ├── NotFound.templ
│   │   └── servicios/          # One .templ per dental specialty
│   └── components/             # Reusable UI (Hero, Navbar, Footer, sliders, etc.)
├── public/                     # Static assets — images, fonts (served with 7d cache)
├── static/
│   └── css/
│       ├── input.css           # Tailwind source + custom theme variables
│       └── styles.css          # Generated, minified output (committed)
├── Makefile                    # Build targets
├── fly.toml                    # Fly.io config (port 3000, region gru, 256MB)
├── flake.nix                   # Nix dev shell + reproducible build
└── .forgejo/workflows/
    └── deploy.yml              # CI: check → containerize → deploy
```

## Pages

| Route | Page |
|-------|------|
| `/` | Home — hero carousel, team, services, partners, sedes + map, reviews |
| `/ubicacion` | 301 → `/#sedes` |
| `/servicios/cirugia-oral` | Oral surgery |
| `/servicios/ortodoncia` | Orthodontics |
| `/servicios/medicina-estetica` | Aesthetic medicine |
| `/servicios/endodoncia` | Endodontics |
| `/servicios/rehabilitacion-oral` | Oral rehabilitation |
| `/servicios/implantalogia-periodoncia` | Implants & periodontics |

## Development

```bash
# One-shot: generate templates + CSS + run server
make serve

# Live reload (Tailwind watch + Air)
make watch
```

Requires: Go, Templ, Air, Tailwind CLI — all provided by `nix develop`.

```bash
nix develop  # enters dev shell with all tools
```

## Build

```bash
# Debug binary
make build

# Production binary (linux/amd64, stripped)
make deploy
```

The production build sequence:
1. `templ generate` — compiles `.templ` → `.go`
2. `tailwindcss -i static/css/input.css -o static/css/styles.css --minify` (from the dev shell)
3. `go build` — produces single static binary

## Deployment

CI runs on push via Forgejo Workflows:

1. **check** (all branches) — validates Nix flake
2. **containerize** (main branch) — builds Docker image via Nix, pushes to `registry.fly.io`
3. **deploy** (main branch) — deploys image to Fly.io

Manual deploy:

```bash
# CI ships a prebuilt image; there is no Dockerfile in the repo.
fly deploy -i registry.fly.io/clinicatorrealba:<tag>
```

Fly.io config: `clinicatorrealba` app, region `gru`, 256MB RAM, auto-start enabled, scales to zero when idle.

### Custom domains

Neither the app nor the workflow configures domains — they are Fly-side state, so
a redeploy will never fix a broken domain. The canonical origin is
`https://clinicatorrealba.cl`; everything else 301s to it.

```bash
fly certs list -a clinicatorrealba   # each hostname must be "Issued"
fly ips list   -a clinicatorrealba   # the A/AAAA the DNS must point at
```

The apex needs A + AAAA records (`.cl` cannot CNAME an apex). `www` needs its own
certificate, otherwise TLS fails for that name while `*.fly.dev` keeps working.

## Security

`cmd/main.go` sets these headers on every response:

- `Content-Security-Policy` (enforcing — see the note below)
- `X-Frame-Options: SAMEORIGIN`
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Permissions-Policy` — camera, microphone and geolocation denied
- `Strict-Transport-Security`

Plus a canonical redirect: `www.clinicatorrealba.cl`, `clinicatorrealba.fly.dev`
and plain HTTP all 301 to `https://clinicatorrealba.cl`, built from a constant,
never from the request `Host`, so a spoofed header cannot turn it into an open
redirect. `/health` is exempt because Fly's checker speaks plain HTTP.

### Content Security Policy

The policy is enforcing. `script-src` is `'self' 'unsafe-eval'`: Alpine resolves
`x-data`/`x-on` expressions through `new Function`, so `'unsafe-eval'` is not
removable without replacing Alpine with its CSP build. There is no
`'unsafe-inline'` for scripts — that is why the theme bootstrap lives in
`public/js/boot.js` rather than an inline `<script>`, and the theme toggle uses a
delegated `data-theme-toggle` listener rather than `onclick`.

`views/layouts/csp_test.go` renders the home page and fails if an inline
`<script>` or an `on*=` handler is ever reintroduced.

Allowed third-party origins are deliberate: `lh3.googleusercontent.com` (review
avatars), `*.ytimg.com` (video thumbnails), `www.google.com` (the maps embed) and
`www.youtube-nocookie.com` (the A-Línea player).

Static assets are served with aggressive cache headers: `/static` → 1 year, `/public` → 7 days.

## SEO

- JSON-LD `Dentist` schema (both locations, specialties, contact)
- Open Graph + Twitter Card meta tags
- Canonical URLs per page
- `robots.txt`, `sitemap.xml`, `manifest.json` served from `cmd/main.go`
- Google domain verification header
