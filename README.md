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
│   │   ├── LocationPage.templ
│   │   ├── NotFound.templ
│   │   └── servicios/          # One .templ per dental specialty
│   └── components/             # Reusable UI (Hero, Navbar, Footer, sliders, etc.)
├── public/                     # Static assets — images, fonts (served with 7d cache)
├── static/
│   └── css/
│       ├── input.css           # Tailwind source + custom theme variables
│       └── styles.css          # Generated, minified output (committed)
├── Makefile                    # Build targets
├── Dockerfile                  # Production image (debian bookworm-slim)
├── fly.toml                    # Fly.io config (port 3000, region gru, 256MB)
├── flake.nix                   # Nix dev shell + reproducible build
└── .forgejo/workflows/
    └── deploy.yml              # CI: check → containerize → deploy
```

## Pages

| Route | Page |
|-------|------|
| `/` | Home — hero carousel, team, services, partners, booking CTA, reviews |
| `/ubicacion` | Two clinic locations with maps |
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

Requires: Go, Templ, Air, Bun, Tailwind CLI — all provided by `nix develop`.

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
2. `bun run build:css` — minifies Tailwind into `static/css/styles.css`
3. `go build` — produces single static binary

## Deployment

CI runs on push via Forgejo Workflows:

1. **check** (all branches) — validates Nix flake
2. **containerize** (main branch) — builds Docker image via Nix, pushes to `registry.fly.io`
3. **deploy** (main branch) — deploys image to Fly.io

Manual deploy:

```bash
fly deploy
```

Fly.io config: `clinicatorrealba` app, region `gru`, 256MB RAM, auto-start enabled, scales to zero when idle.

## Security

`cmd/main.go` sets these headers on every response:

- `X-Frame-Options: DENY`
- `Content-Security-Policy`
- `Strict-Transport-Security`
- HTTPS redirect middleware

Static assets served with aggressive cache headers: `/static` → 1 hour, `/public` → 7 days.

## SEO

- JSON-LD `Dentist` schema (both locations, specialties, contact)
- Open Graph + Twitter Card meta tags
- Canonical URLs per page
- `robots.txt`, `sitemap.xml`, `manifest.json` served from `cmd/main.go`
- Google domain verification header
