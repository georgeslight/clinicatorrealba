# Building a Patient Portal on Top of Dentalink — What Happened and Why

*A teaching breakdown of the customer-account + booking + calendar feature added to clinicatorrealba.cl in July 2026.*

---

## Step 1: The approach we took, and the reasoning behind it

The request sounded simple: "customers create an account, book appointments, see a calendar." But the very first thing we did was **read the Dentalink API documentation before writing a single line of code**. That reading changed everything, because it revealed two facts that dictated the whole architecture:

1. **Dentalink has no concept of a patient logging in.** Its API uses ONE clinic-level token that can see every patient, every appointment, every invoice in the clinic. It's an admin key, not a user key.
2. **There's no sandbox and no webhooks.** You can't get a test environment, and Dentalink can't call *you* when something changes — you always have to ask it.

Fact #1 is the big one. Think of the Dentalink token like the master key to the clinic's filing cabinet. You'd never hand the master key to a patient just so they can look at their own folder. So the architecture became:

```
Patient's browser ──> Our Go server ──> Dentalink API
   (session cookie)    (holds the master key,
                        shows each patient ONLY their folder)
```

The Go server is a **bouncer with the master key**. Patients authenticate with *us*; we use the master key on their behalf and only ever show them their own data.

For the patient login itself we chose **magic links**: you type your email, we send you a one-time link, clicking it logs you in. For storage, **SQLite in a single file** on a Fly.io volume — holding only three tiny tables (users, sessions, login tokens). Appointments are never copied into our database; they're fetched live from Dentalink every time. Dentalink stays the single source of truth.

## Step 2: Roads not taken — and why

**Passwords instead of magic links.** Rejected for three compounding reasons. Passwords need hashing, strength rules, a "forgot password" flow (which is… an email link, i.e. you build magic links *anyway*, plus everything else), and separate email verification. Magic links collapse authentication and email verification into one mechanism. For a dental clinic where patients log in maybe 4 times a year, remembering a password is worse UX, not better. The road not taken had strictly more code and more attack surface.

**Google OAuth.** Tempting (no email sending needed!), but it excludes everyone without a Google account, adds a Google Cloud console dependency, and the clinic's audience skews older — "click the link we emailed you" beats "authorize with Google" for that demographic.

**Calling Dentalink from the browser with JavaScript.** Instantly fatal: the token would be visible in DevTools to anyone. This is the single most important rejection to understand. Any time an API gives you one privileged key, a server-side proxy is *mandatory*, not optional.

**Mirroring appointments into our own database.** We considered syncing citas into SQLite so the calendar renders even if Dentalink is slow. Rejected: synchronization is one of the two famously hard problems in computer science. The clinic staff also books appointments through Dentalink's own UI all day — our mirror would go stale within minutes. Fetch-live is slower but *always correct*.

**Postgres / Turso instead of SQLite.** For a single-machine app storing three tables of a few thousand rows, Postgres is a truck to deliver a letter. SQLite is one file, zero network hops, zero monthly cost. The tradeoff (only one machine can write) matches Fly's single-machine deployment anyway.

**A JavaScript calendar widget (FullCalendar etc.).** The site's philosophy is zero custom JS (a deliberate earlier decision — pure CSS view transitions, server-rendered pages). A month grid is just a 7-column CSS grid; the server can compute which day gets which appointment. No widget needed.

## Step 3: How the pieces connect

The build order wasn't random — each layer only depends on layers below it:

```
1. store/        (SQLite: users, sessions, login_tokens)   ← no dependencies
2. dentalink/    (API client + mock)                        ← no dependencies
3. portal/auth   (magic links, sessions, CSRF)              ← needs store
4. portal/       (booking, calendar handlers)               ← needs store + dentalink
5. views/cuenta/ (templ pages)                              ← needs handler data
6. cmd/main.go   (wires everything)                         ← needs all of it
```

The **interface** `dentalink.API` is the keystone. Both the real HTTP client and a `Mock` implement it. Because handlers only know the interface, we built and fully tested the entire portal *before the clinic owner has even created an API token*. Flip `DENTALINK_MOCK=1` and the whole flow runs on fixture data.

The booking flow is a chain of pages where each page's form carries forward the accumulated choices as hidden fields — like a relay race passing a baton: *pick service/branch/day* → *pick a time slot* → *confirm summary* → *create*. No JavaScript state, no server-side "draft booking" storage; the state lives in the HTML forms themselves.

## Step 4: Tools chosen, and what would change if we picked differently

| Choice | Why | If we'd picked differently |
|---|---|---|
| `modernc.org/sqlite` | Pure Go — no CGO. The project builds with Nix and cross-compiles for Fly; CGO would complicate both. | `mattn/go-sqlite3` is faster but needs a C compiler in every build environment. |
| Plain SMTP via `net/smtp` (STARTTLS :587) | Same mailer pattern as totoeventos: no vendor, no SDK, one file. Includes header-injection guard (`noCRLF`) and email validation with MX lookup. | A transactional-email API (Resend/SES) trades vendor lock-in for outsourced deliverability. First version used Resend; swapped to SMTP to match totoeventos. |
| templ + Tailwind | Already the site's stack. New pages copy existing patterns (`bg-[#1e2733]` dark cards, `font-didot` headings, `#2cd5c4` accent). | Introducing anything else would fork the codebase into two styles. |
| Go 1.22+ `http.ServeMux` method routing (`"GET /cuenta"`) | Stdlib now does method+path matching; no router dependency. | chi/gorilla would work but add a dependency for zero gain here. |
| SHA-256 hashing of tokens/session IDs at rest | If someone steals the SQLite file, they still can't impersonate sessions — the cookie value never touches disk. | Storing raw tokens is a classic breach amplifier. |

## Step 5: Tradeoffs — both sides of each coin

- **Live Dentalink fetches** (correctness) vs. **latency**: every dashboard load makes 2–3 upstream API calls. Mitigated by caching the slow-changing catalogs (dentists, branches, states) for an hour — same pattern as the existing Google-reviews cache.
- **Magic links** (simplicity, verified email) vs. **email dependency**: if the SMTP server is down or mail lands in spam, nobody can log in. There is no fallback login. Accepted because the failure mode is rare and recoverable ("try again in an hour").
- **SQLite on one machine** (zero ops) vs. **no horizontal scaling**: `min_machines_running = 0` + volume means the first visitor after idle waits for a cold start. For a clinic's traffic this is fine; for a startup dashboard it wouldn't be.
- **Server-rendered forms, zero JS** (robustness, philosophy) vs. **snappiness**: picking a different day = full page reload. Deliberate. The pages are tiny and gzip-compressed; reloads are ~instant.
- **24-hour cancel/reschedule cutoff enforced server-side** (protects the clinic from 3 a.m. no-show cancels) vs. **patient convenience**: under 24 h the UI says "call us."

## Step 6: The mess — mistakes and dead ends we actually hit

1. **The `__Host-` cookie trap.** We set the session cookie as `__Host-session` with `Secure` always on — textbook hardening. Then the curl tests failed mysteriously: curl silently refuses to *send* `Secure` cookies over plain `http://localhost`. Fix: the cookie name and `Secure` flag now derive from `BASE_URL` — production (https) gets the hardened `__Host-` cookie, local dev gets a plain one. Lesson: security attributes have environment prerequisites; hardcode them and dev breaks silently.
2. **The lying grep.** Testing "how many time slots rendered?" with `grep -c 'name="hora"'` returned **1** and caused a minor heart attack. The HTML is one long line — `grep -c` counts *lines* with a match, not matches. `grep -o | wc -l` revealed all 40 slots were there. The bug was in the test, not the code. Always ask: "is my measurement broken, or my system?"
3. **A "zero-JS site" that wasn't.** Memory said the site had no custom JS. Reading the navbar revealed Alpine.js was loaded all along. Didn't change the plan (portal pages still use none), but it corrected a false belief before it could misdirect a decision. Verify remembered facts against the code.
4. **Assumed one clinic branch; found two.** The plan said "single sucursal." The JSON-LD in the base layout lists two addresses (Huechuraba, Lo Barnechea). The booking form gained a branch selector, cheap because it was caught before implementation. Exploration pays for itself.

## Step 7: Pitfalls for next time — "wish someone had told me"

- **Estado IDs are clinic-specific.** Dentalink's appointment states ("Confirmada", "Anulada"…) have different numeric IDs per clinic. Never hardcode `id_estado: 3`. We resolve them at runtime by name matching — and even that needs confirming with the owner before go-live.
- **Date formats within one API can disagree.** `/citas` speaks `YYYY-MM-DD`; `/agendas` returns `DD/MM/YYYY`. The client normalizes at the boundary so the rest of the code sees one format. Normalize at the edges, always.
- **No sandbox means your first real request is production.** Plan a read-only smoke test (list branches, dentists, states) before any write. Coordinate the first test booking with clinic staff so a real human isn't confused by a ghost appointment.
- **Account linking is an impersonation vector.** "Enter your RUT to see your appointments" = anyone can read anyone's dental history. We only link accounts to patient records through *proven email ownership* (the magic link). If the emails don't match, the user gets a fresh patient record instead — annoying but safe. When identity is fuzzy, fail toward creating duplicates, never toward exposing data.
- **A slot can vanish between showing it and booking it.** Another patient (or the receptionist) can take 10:00 while your user stares at the confirm page. There is no reservation lock in the API. Handle the create-error by re-rendering the slot list with "that time is gone" — don't 500.
- **Rate-limit anything that sends email**, or someone's script turns your login form into a spam cannon and your domain reputation dies with it.

## Step 8: What an expert sees that a beginner misses

- **The architecture was decided by the API's auth model, not by preference.** A beginner starts with "React or not?" An expert starts with "who holds which secret?" — and everything else follows from the single admin token.
- **The interface (`dentalink.API`) isn't abstraction for beauty — it's a schedule decoupler.** It let development finish weeks before the external dependency (owner's token) arrives. Interfaces earn their keep when they cut a dependency edge, not when they "might be useful."
- **Hashes at rest, everywhere.** Session IDs and login tokens are stored as SHA-256 hashes. The database can leak without a single session being hijackable. Beginners hash passwords; experts hash *every* bearer credential.
- **Enumeration resistance in a boring form.** The login page answers "check your email" whether or not the account exists. Otherwise the form doubles as a "is this person a patient of this clinic?" oracle — a medical-privacy leak hiding in UX copy.
- **Ownership checks on every mutation.** `ownedCitaParam` verifies the cita belongs to the logged-in patient on *every* cancel/reschedule, not just when rendering the button. Hidden form fields are user input; buttons are not access control.
- **The 20-page pagination cap and 1 MB response limit** in the client: quiet guards against an upstream bug looping forever or a huge response eating the 256 MB VM. Experts bound every loop that depends on someone else's data.

## Step 9: Lessons that transfer anywhere

1. **Read the docs before designing, not after.** One hour of reading determined the entire architecture and surfaced the deal-breaker (single admin token) that made half the "obvious" designs impossible. Cheapest hour of the project.
2. **When integrating any third-party system, find out who holds the keys first.** Stripe, Twilio, OpenAI, Dentalink — the shape of your app is downstream of their credential model.
3. **Build the fake before you have the real.** The mock unblocked everything. This works for payment providers, ML APIs, hardware — anything you don't control yet. Define the interface, fake it, ship the rest.
4. **State needs a single owner.** Appointments live in Dentalink, accounts live in SQLite, and neither duplicates the other. Most sync bugs in software are two systems both believing they own the same fact.
5. **Test the flow, not the functions.** The curl script walked login → profile → book → double-book → reschedule → cancel → foreign-ID attack, in order, like a real (and slightly malicious) user. It caught the cookie bug that unit tests never would have.
6. **Every "weird" requirement is a policy question in disguise.** Which estado is a web booking? How late can you cancel? Those aren't technical decisions — they're the clinic owner's decisions, and the code just enforces them. Flag them early; don't invent answers.

---

### Go-live checklist (the part that still needs the clinic owner)

1. Owner creates token: Dentalink → *Configuración API* (scope: pacientes r/w, citas r/w, estados r, agendas r, dentistas r, sucursales r) → `fly secrets set DENTALINK_TOKEN=...`
2. Owner enables *agenda online* per bookable dentist in Dentalink.
3. Confirm estado names for "web booking" + "cancelled" (code auto-detects "no confirmada"/"anulada|cancelada" — verify against `GET /citas/estados`).
4. SMTP account for the domain (SPF/DKIM configured): `fly secrets set SMTP_HOST=... SMTP_USER=... SMTP_PASS=...` (optional `SMTP_PORT`, `CONTACT_FROM`)
5. `fly volumes create portal_data --region gru --size 1`
6. Deploy; run read-only smoke test; one coordinated test booking + cancel.
