# Clínica Torrealba

Marketing site for Clínica Torrealba, a dental and aesthetic medicine clinic with
two locations in Santiago, Chile: La Dehesa and Huechuraba.

The site is server-rendered Go with Templ templates. There is no database and no
API keys. The server is one static binary, and assets live in `public/` and
`static/`.

## A rewrite of the Next.js site

This is version 2 of the site. The original lives in
[clinica-torrealba](https://github.com/georgeslight/clinica-torrealba) and was
built with Next.js 16, React, and Vercel.

The rewrite keeps the content, layout, and URLs, and replaces the JavaScript
stack with a plain Go server. Pages render as HTML on the server. Alpine.js
handles sliders and menus. Maps use keyless iframe embeds, so there is no Google
Maps API key.

Two routes differ from the original:

- `/ubicacion` redirects to `/#sedes`; locations live on the home page.
- `/servicios/ortodoncia/a-linea` is new.

## Architecture

The site has no database. All content, including text, team members, locations,
and page metadata, lives in Go structs under `internal/model/`. Views read those
structs, so adding a team member or a partner means editing one Go file.

Requests flow through `cmd/main.go`:

1. Middleware sets security headers, redirects other hostnames to
   `https://clinicatorrealba.cl`, and compresses HTML and CSS.
2. A handler picks the page component and its metadata.
3. Templ renders the page inside a shared layout with the head, navbar, and
   footer.

Two external sources are fetched by the server and cached in memory for an hour:
Google Reviews and the A-Línea YouTube feed. If either fails, the page still
renders.

### Project layout

```
cmd/main.go           routes, middleware, handlers
internal/model/       page content: home, team, specialities, partners,
                      convenios, locations, page metadata
internal/videos/      YouTube feed for the A-Línea page
views/layouts/        shared page shell
views/pages/          home, 404, one page per specialty
views/components/     hero, navbar, footer, sliders, reviews
public/               images, fonts, JavaScript
static/               Tailwind source, generated CSS, robots, sitemap
flake.nix             dev shell and Fly image
Makefile              build and development commands
fly.toml              Fly app config
```

## Development

```bash
nix develop     # Go, Templ, Air, Tailwind, flyctl
make serve      # generate templates and CSS, run on :3000
make watch      # Tailwind watch and Air live reload
go test ./...
```

`*_templ.go` and `static/css/styles.css` are generated and gitignored. A fresh
clone needs `make templ css` before `go build`.

## Deployment

Pushing to `main` runs `.forgejo/workflows/deploy.yml`. The workflow runs
`nix flake check`, builds the container image from `flake.nix`, pushes it to
`registry.fly.io`, and deploys it with `flyctl`. There is no Dockerfile.

```bash
fly deploy -i registry.fly.io/clinicatorrealba:<tag>   # redeploy a built image
```

`clinicatorrealba.cl` is the canonical address. `www`, the `fly.dev` hostname, and
plain HTTP all redirect to it. DNS records and TLS certificates are configured in
Fly.
