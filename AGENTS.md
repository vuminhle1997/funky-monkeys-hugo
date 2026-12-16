# AGENTS.md — funky-monkeys-hugo

## 1. Project Identity & Domain

`funky-monkeys-hugo` is the production web platform and booking backend for **Funky Monkeys** (`funky-monkeys.show`), a Berlin-based show, dance, and acrobatics crew performing across Germany and Europe.

The repository follows a strict two-tier architecture:

1. **Static Frontend (`site/`)**: Built with **Hugo Extended** (`>= 0.145.0`) and **Tailwind CSS**, supporting German (`de`, default) and English (`en`), structured around Apple Human Interface Guidelines (HIG) craft, WCAG 2.2 AA accessibility, German DSGVO/DDG legal compliance, and Technical SEO + Generative Engine Optimization (GEO).
2. **SMTP Booking Microservice (`cmd/mailer/` & `internal/`)**: A lightweight, stateless **Go** (`>= 1.23`) HTTP backend using `go-chi/chi/v5`, `joho/godotenv`, and standard-library `net/smtp` + `crypto/tls` to validate and forward booking inquiries via TLS-encrypted SMTP.
3. **Container Runtime (`Dockerfile`, `docker-compose.yml`, `Caddyfile`)**: Multi-stage hardened Docker builds served behind Caddy with strict security headers and `/api/*` reverse proxying.

---

## 2. Repository Map & Ownership Boundaries

```text
funky-monkeys-hugo/
├── AGENTS.md                          # Canonical root agent instructions (Codex + Antigravity)
├── GEMINI.md                          # Antigravity / Gemini CLI entry point & browser/workflow rules
├── Makefile                           # Deterministic verification gates (make check, make docker-check)
├── .golangci.yml                      # Strict Go linter configuration
├── .env.example                       # Environment variable contract (do not commit .env)
├── .agents/
│   ├── PLANS.md                       # Execution plan template for multi-file tasks
│   └── skills/                        # Mandatory domain skills (load before editing)
│       ├── harness-verification/SKILL.md
│       ├── hugo-templating/SKILL.md
│       ├── tailwind-styling/SKILL.md
│       ├── apple-hig-web/SKILL.md
│       ├── modern-web-guidance/SKILL.md
│       ├── gdpr-legal-compliance/SKILL.md
│       ├── seo-geo/SKILL.md
│       ├── golang-smtp-service/SKILL.md
│       └── docker-deployment/SKILL.md
├── .agent/
│   ├── rules/repo-invariants.md       # Always-on Antigravity guardrails
│   └── workflows/                     # Reusable Antigravity slash workflows (/verify, /new-show)
├── .codex/
│   └── config.toml                    # Codex CLI sandbox, approval & secret-exclusion policy
├── cmd/
│   ├── AGENTS.md                      # Scoped Go backend instructions
│   └── mailer/main.go                 # Go entrypoint: godotenv, DI wiring, http.Server, graceful shutdown
├── internal/
│   ├── config/                        # Typed env configuration & validation
│   ├── httpapi/                       # go-chi/chi/v5 router, CORS, honeypot, rate limiter, handlers, tests
│   └── mailer/                        # Mailer Sender interface + net/smtp & crypto/tls implementation
├── site/
│   ├── AGENTS.md                      # Scoped Hugo/Tailwind/SEO/GDPR frontend instructions
│   ├── hugo.toml                      # Multilingual (de/en) config, permalinks, imaging, markup
│   ├── assets/                        # Tailwind CSS entrypoint, self-hosted fonts, vanilla JS, brand media
│   ├── content/                       # Markdown content & page bundles (de + en)
│   ├── i18n/                          # de.toml & en.toml translation dictionaries
│   ├── layouts/                       # baseof.html, partials/, shortcodes/
│   └── static/                        # robots.txt, llms.txt, favicons
├── Dockerfile
├── docker-compose.yml
└── Caddyfile
```

### Protected & Generated Paths (Do Not Hand-Edit)

- `.env` — Local runtime secrets. Do not read, print, log, or commit `.env`. Only modify `.env.example`.
- `site/public/` — Generated Hugo build output (gitignored).
- `site/resources/_gen/` — Hugo Pipes build cache (do not hand-edit).
- `go.sum` — Update exclusively via `go mod tidy`.

---

## 3. Architectural Invariants

1. **Zero Heavy Frontend Frameworks**:
   - Do **not** introduce React, Vue, Svelte, Angular, or jQuery.
   - All content must render natively in static HTML built by Hugo. Use lightweight vanilla ES6+ JavaScript (`<script defer>`) only for progressive enhancement (mobile navigation drawer, two-click video facade, async `fetch()` submission to `/api/contact`).
2. **German/EU Privacy & Zero-Tracker Default (DSGVO / DDG)**:
   - Do not load third-party CDNs on initial page load (no Google Fonts CDN, no external icon/JS CDNs, no unconsented analytics). Self-host all fonts, CSS, and scripts under `site/assets/` or `site/static/`.
   - Third-party embeds (YouTube/Vimeo showreels) must use a static local poster image and load the external iframe (`youtube-nocookie.com`) **only** after explicit user click (`2-Klick-Lösung`).
   - Every page footer (`de` and `en`) must link to **Impressum** (`§ 5 DDG`) and **Datenschutzerklärung** (`Art. 13 DSGVO`).
3. **Stateless Go SMTP Microservice**:
   - Expose `GET /healthz` (`200 OK`) and `POST /api/contact` (`202 Accepted` on valid submission or silent honeypot hit; `400`/`429`/`502` JSON errors otherwise).
   - Enforce `http.MaxBytesReader` (32 KB), `json.Decoder.DisallowUnknownFields()`, hidden honeypot trap, per-IP token-bucket rate limiting, and `\r`/`\n` header-injection stripping.
   - **No PII Persistence**: Forward inquiries via TLS-encrypted SMTP (`465` implicit TLS or `587` STARTTLS) and do not write visitor names, email addresses, message bodies, or raw IPs to persistent disk logs or databases.
4. **Routing & Reverse-Proxy Contract**:
   - Public static assets and pages resolve at `/*`.
   - Backend endpoints resolve under `/api/*` (and `/healthz` internally).
   - Security headers (`Content-Security-Policy`, `Strict-Transport-Security`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`) are enforced at the Caddy edge.

---

## 4. Mandatory Skills Matrix

Before modifying any subsystem, read the corresponding skill file(s) in `.agents/skills/`:

| Subsystem / Task                                                | Mandatory Skill File(s)                         |
| :-------------------------------------------------------------- | :---------------------------------------------- |
| **Any task (Verification & Hygiene)**                           | `.agents/skills/harness-verification/SKILL.md`  |
| **Hugo layouts, partials, shortcodes, content, i18n**           | `.agents/skills/hugo-templating/SKILL.md`       |
| **Tailwind CSS tokens, responsive layout, themes**              | `.agents/skills/tailwind-styling/SKILL.md`      |
| **Visual hierarchy, spacing, touch targets, motion, depth**     | `.agents/skills/apple-hig-web/SKILL.md`         |
| **Semantic HTML5, WCAG 2.2 AA a11y, Core Web Vitals, security** | `.agents/skills/modern-web-guidance/SKILL.md`   |
| **Impressum, Datenschutz, two-click embeds, PII minimization**  | `.agents/skills/gdpr-legal-compliance/SKILL.md` |
| **Technical SEO, JSON-LD schema, `hreflang`, GEO & `llms.txt`** | `.agents/skills/seo-geo/SKILL.md`               |
| **Go HTTP handlers (`go-chi`), `godotenv`, validation, SMTP**   | `.agents/skills/golang-smtp-service/SKILL.md`   |
| **Dockerfile, Docker Compose, Caddyfile, container hardening**  | `.agents/skills/docker-deployment/SKILL.md`     |

---

## 5. Standard Build & Verification Commands

- **Run Full Verification Gate**: `make check`
- **Frontend Only (Hugo strict build + JSON-LD validation)**: `make hugo-check`
- **Backend Only (`gofmt` + `go vet` + `go test -race`)**: `make go-check`
- **Container & Healthcheck Smoke Test**: `make docker-check`
- **Local Hugo Dev Server**: `hugo server -s site -D --port 1313`
- **Local Go SMTP Server**: `go run ./cmd/mailer`

---

## 6. Multi-File Change & Definition of Done

1. **Plan First on Cross-Cutting Changes**: For tasks touching 3+ files or crossing frontend/backend boundaries, draft a brief plan using `.agents/PLANS.md` listing all coupled touchpoints (`de` + `en` content, `i18n/*.toml`, `seo-schema.html`, `llms.txt`, Go DTOs/tests).
2. **Definition of Done**: A task is complete **only** when:
   - All relevant skill rules have been applied.
   - `make check` passes with zero errors and zero Hugo/Go warnings.
   - `make docker-check` passes if `Dockerfile`, `docker-compose.yml`, `Caddyfile`, or `cmd/` changed.
   - `git status` contains no stray build artifacts or secret files.
