# Making clinicatorrealba.cl Load Faster — A Complete Breakdown

## Step 1: The approach I took, and why

Before touching anything, I asked one question: **what does the browser actually have to download and wait for before the visitor sees the page?**

Website speed is a waterfall problem. The browser fetches HTML, which points to CSS, which may point to fonts, and somewhere in there JavaScript and images arrive. Every arrow in that chain is a round trip over the network. The game is: make each item smaller, and — more importantly — make the chain shorter.

So my starting point was reconnaissance, not code:

1. Read `cmd/main.go` to see how the server delivers things (compression, caching).
2. Read `BaseLayout.templ` — the `<head>` is the "table of contents" of the waterfall.
3. Measure every asset: `du` and `find -size +50k` on `public/`.
4. Check what the CSS build actually produces, not what the source says it produces.

That last one paid off enormously — see Step 6.

**Analogy:** think of the page load as a restaurant order. The kitchen (server) can be fast, but if the waiter has to drive across town to fetch the salt (Google Fonts CDN), then come back, then drive out again for the pepper (Alpine.js CDN), dinner is late no matter how good the kitchen is. My job was to stock everything in the kitchen.

## Step 2: Roads not taken, and why

- **Adding a CDN (Cloudflare) in front of the site.** Would genuinely help — the server is in São Paulo, visitors are in Santiago. Rejected for now because it's an infrastructure decision the owner should make, not a code change I can quietly do. It also masks problems rather than fixing them; a 424 KB logo is still wasteful even when cached at the edge.

- **Rewriting the gzip middleware to precompress assets or use Brotli.** Real gain exists (Brotli ≈ 15–20 % smaller than gzip on text), but the HTML is only 16 KB gzipped already. Effort high, payoff tiny. Classic case of optimizing the thing that's fun instead of the thing that's slow.

- **Converting images to AVIF.** AVIF beats WebP by ~20–30 %, but the previous commits had just standardized on WebP, browser support edge cases exist, and the *dimensions* were the real crime (5000 px images shown at 144 px). Fixing dimensions gave a 97 % reduction; changing codec would have added maybe 3 % more. Fix the big number first.

- **Keeping Google Fonts but adding `preconnect`.** This is the standard half-fix: `<link rel="preconnect" href="https://fonts.gstatic.com">` warms up the connection early. I rejected it because self-hosting removes the extra origin *entirely* — zero DNS, zero TLS handshake, and the font file rides the same warm HTTP/2 connection as everything else. Preconnect is what you do when you *can't* self-host.

- **Setting `min_machines_running = 1` on Fly.io myself.** The app scales to zero, so the first visitor after idle waits several seconds for a cold boot. This is probably the single biggest "why is it slow" a real visitor feels. But it costs money every month, so it's flagged as a recommendation, not made silently.

## Step 3: How the pieces connect

The changes form a chain that mirrors the browser's own loading order:

1. **HTML head** (`BaseLayout.templ`) — now preloads the two above-the-fold fonts and loads Alpine.js locally. This is the *manifest* that steers everything after it.
2. **CSS** (`input.css` → `styles.css`) — no longer imports a remote stylesheet, so the CSS file is self-contained. The `@font-face` rules point at local woff2 files.
3. **Fonts** (`public/fonts/`) — subsetted woff2 files, tiny, preloaded, cached 7 days immutable.
4. **JavaScript** (`public/js/alpine-3.15.12.min.js`) — same origin, version-pinned filename so the 7-day cache can never serve a stale version after an upgrade.
5. **Hero** (`Hero.templ`) — first carousel image now server-rendered so the largest visual element paints *before* JavaScript runs, breaking the "wait for Alpine" dependency.
6. **Images** (`public/`) — resized to at most 2× their display size.
7. **Server** (`cmd/main.go`) — `immutable` added to the cache header, so repeat visitors' browsers don't even revalidate.

The order matters: 1–3 attack the *critical rendering path* (what blocks first paint), 4–5 attack *interactivity and LCP*, 6–7 attack *bandwidth and repeat visits*.

## Step 4: Tools and methods, and why those

- **`fonttools`/`pyftsubset` (via a Nix ephemeral shell)** for font conversion and subsetting. The dev shell had no font tooling, and instead of installing anything permanently I used `nix shell --expr 'python3.withPackages (p: [p.fonttools p.brotli])'` — a throwaway environment that vanishes afterwards. Alternative: JS packages via Bun (`wawoff2`) — messier, needs a package.json dance. `pyftsubset` is the industry standard; Google Fonts itself uses it.
- **ImageMagick (also via Nix shell)** for resizing. `cwebp` alone can't read WebP as *input* (ironic but true — it only encodes), so ImageMagick's WebP delegate was the practical choice.
- **`curl` + Google Fonts CSS API** to obtain the Montserrat variable font. Requesting the CSS with a browser User-Agent makes Google return woff2 URLs with unicode-range subsets; I took only the `latin` subset file (40 KB covers weights 100–900 because it's a *variable* font).
- **Grep before surgery.** Before deleting the italic variant of Montserrat, I grepped the templates for `italic` — zero hits — so the italic file was never downloaded. Measurement before action.

If I had picked differently: installing tools globally would pollute the machine; using an online font converter would mean uploading licensed font files to a third party (Didot and HelveticaNeue are commercial faces — keep them at home).

## Step 5: Tradeoffs

| Prioritized | Sacrificed | Why it's worth it |
|---|---|---|
| First paint speed (fonts, hero, CSS chain) | The carousel's 2nd–5th images still download eagerly | They did before too (a JS loop force-preloaded them); changing that risks a blank flash mid-rotation |
| Tiny font files via latin subsetting | Glyph coverage beyond Latin + typographic extras | Site is Spanish-only; every needed accent (á é í ó ú ñ ü ¿ ¡) lives in U+0000–00FF |
| Self-hosted everything | Automatic updates from CDNs | A marketing site wants stability, not surprise Alpine upgrades; version is pinned in the filename |
| `immutable` cache header | Can't hot-swap an asset under the same URL for 7 days | Discipline required: new asset ⇒ new filename. The Alpine file already follows this |
| Aggressive logo shrink (288 px) | Logos would blur on a hypothetical redesign showing them larger | Originals live in git history — recoverable in one command |

## Step 6: Mistakes and dead ends — the mess

This project had a **pre-existing half-finished migration**, and finding it was the most valuable moment of the session:

- The *generated* `styles.css` on disk referenced `/public/fonts/Montserrat-latin.woff2` — **a file that did not exist anywhere**. Meanwhile the *source* `input.css` still had the Google Fonts `@import`. Someone (possibly an earlier session) had started self-hosting Montserrat, generated the CSS, and then the source got reverted or the font file was never committed. Depending on which build got deployed, the live site either did a render-blocking round trip to Google **or silently served no Montserrat at all** (404 → fallback font). I finished the migration properly: downloaded the font, fixed the source, rebuilt.
- The README claims `styles.css` is "committed" — it isn't (`git show HEAD:static/css/styles.css` fails). Documentation lied; only the build output told the truth.
- My first Nix attempt failed: `nix shell nixpkgs#python3Packages.fonttools ... -c python3` — no `python3` in PATH, because separate Nix packages don't compose into one Python environment. Fix: `python3.withPackages`, which builds a single env where fonttools can actually import brotli.
- First conversion pass (plain woff→woff2, no subsetting) left HelveticaNeue at 154 KB. Only then did I think to *subset* — 16 KB. Lesson: conversion changes the container; subsetting changes the contents. The contents were the problem.

## Step 7: Pitfalls for next time — "wish someone told me"

1. **Font preloads need `crossorigin` even for same-origin fonts.** Quirk of the spec: font fetches are always CORS-mode. Omit it and the browser downloads the font *twice*.
2. **`@import url(...)` at the top of your CSS is a hidden serial chain**: HTML → CSS → *then* discover the import → fetch remote CSS → *then* discover font URLs → fetch fonts. Three round trips before text settles.
3. **Check rendered size vs. file size for every image.** A 5000 px logo in a 144 px slot is a 97 % waste that no compressor will fix — resolution, not quality, was the problem.
4. **Verify what your build *outputs*, not what your source *says*.** The stale-CSS bug was invisible in `input.css` and obvious in `styles.css`.
5. **`immutable` + versioned filenames go together.** One without the other either wastes revalidations or serves stale files.
6. **Client-side-rendered above-the-fold content = invisible until JS arrives.** The whole right half of the hero didn't exist until Alpine parsed. Server-render at least the first frame of any carousel.
7. **Scale-to-zero hosting trades money for a multi-second first impression.** Know that you made that trade.

## Step 8: What an expert sees that a beginner misses

- A beginner optimizes *file sizes*. An expert optimizes *the dependency graph*. Cutting a 250 KB font to 16 KB is nice; removing an entire third-party origin from the critical path is nicer, because latency (round trips) dominates bandwidth on modern connections. The font chain fix helps every visitor on every page forever; the byte savings mostly help slow connections.
- An expert notices what's *missing*: no `Montserrat-latin.woff2` on disk despite CSS referencing it. Beginners debug what's present; experts inventory what should be present.
- An expert reads the deployment config as part of "why is the site slow." `min_machines_running = 0` never shows up in Lighthouse, but it's seconds of real-user latency.
- An expert distrusts labels: the site "used Google Fonts" per the source, "used local fonts" per the build output, and possibly "used no fonts" in production. Truth lives in what actually ships.

## Step 9: Lessons for completely different projects

1. **Shorten chains before shrinking links.** In any pipeline — CI builds, data ETL, even a morning routine — serial dependencies cost more than heavy steps. The Google Fonts fix is the same move as caching a dependency in CI instead of downloading it every run.
2. **Measure the gap between intent and artifact.** The stale CSS is the same bug as a deployed config that drifted from the repo, or a report generated from last month's data. Periodically diff "what we say" against "what exists."
3. **Right-size to actual consumption.** 5000 px logos in 144 px slots = over-provisioned servers at 3 % utilization = a 40-page report nobody reads past page 2. Find the display size, provision 2×, stop.
4. **Finish migrations or revert them.** Half-done migrations are worse than either endpoint — they create states nobody can reason about.
5. **Use ephemeral tooling.** The Nix throwaway shells are the general principle of "leave no trace": get the tool, do the job, let it vanish. Docker one-shots and `npx`/`uvx` are the same idea elsewhere.
6. **The mess is the signal.** The most important finding wasn't planned — it appeared because I verified the build output instead of trusting the source. Build verification into the plan; discoveries live there.

---

## Appendix: exact numbers

| Asset | Before | After |
|---|---|---|
| HelveticaNeue font | 250 KB woff | 16 KB woff2 (latin subset) |
| Didot font | 50 KB woff | 22 KB woff2 (latin subset) |
| Montserrat | remote Google CSS + font (2 extra origins) | 40 KB local woff2, variable 100–900 |
| 9 partner/convenio logos (5000 px) | ~1.75 MB | ~52 KB (288 px) |
| 7 service images (1920 px) | ~1.02 MB | ~407 KB (1280 px) |
| Alpine.js | jsdelivr CDN (extra origin) | 48 KB local, version-pinned |
| `public/` total | 5.2 MB | 2.7 MB |
| Hero right half | invisible until Alpine ran | first image server-rendered, `fetchpriority=high` |
| `/public` caching | `max-age=604800` | `max-age=604800, immutable` |

**Recommended next (owner decisions):** `min_machines_running = 1` on Fly.io to kill cold starts (~$2–3/mo); a CDN in front for Santiago-local latency.
