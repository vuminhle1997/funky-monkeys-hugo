# GEMINI.md — Google Antigravity & Gemini CLI Instructions

## 1. Canonical Constitution Inheritance

This repository's core architecture, invariants, protected paths, and verification gates are defined in **`AGENTS.md`** at the repository root.

- Treat `AGENTS.md` (plus scoped `site/AGENTS.md` and `cmd/AGENTS.md` when working inside those directories) as authoritative.
- Before editing files in any domain, read the matching skill specification in **`.agents/skills/<skill-name>/SKILL.md`**.

---

## 2. Antigravity Execution Protocol

### Phase 1: Plan & Scope

- For any multi-file feature, new show page, schema update, or backend endpoint change, outline an execution plan modeled on `.agents/PLANS.md` before writing code.
- Identify all coupled files upfront so German (`de`) and English (`en`) content, `site/i18n/{de,en}.toml`, `site/layouts/partials/seo-schema.html`, `site/static/llms.txt`, and Go unit tests stay synchronized in a single pass.

### Phase 2: Implement with Strict Boundaries

- Do not access `.env`, print environment secrets, or modify generated files under `site/public/` or `site/resources/_gen/`.
- Keep changes minimal, idiomatic, and strictly scoped to the user's request—avoid unrelated refactoring.
- When writing Go code (`cmd/`, `internal/`), follow the Senior Go patterns in `.agents/skills/golang-smtp-service/SKILL.md` (`go-chi/chi/v5`, `joho/godotenv`, `log/slog`, `net/smtp` + `crypto/tls`, table-driven `httptest` suites).
- When writing Hugo templates or CSS (`site/`), apply Apple HIG visual clarity (`.agents/skills/apple-hig-web/SKILL.md`), WCAG 2.2 AA accessibility (`.agents/skills/modern-web-guidance/SKILL.md`), DSGVO/DDG rules (`.agents/skills/gdpr-legal-compliance/SKILL.md`), and SEO/GEO metadata (`.agents/skills/seo-geo/SKILL.md`).

### Phase 3: Deterministic CLI & Browser Verification

1. **CLI Gate (Mandatory)**: Run `make check` in the terminal and resolve every warning or test failure before concluding:
   - `hugo -s site --minify --gc --panicOnWarning`
   - JSON-LD syntax & canonical tag validation across `site/public/**/*.html`
   - `gofmt -s -l cmd internal` (must return empty)
   - `go vet ./...` and `go test -race -cover ./...`
   - `golangci-lint run ./...` (when installed locally)
2. **Container Gate (When Infra/Entrypoint Changes)**: Run `make docker-check` to verify `docker compose config -q`, multi-stage build success, and `/healthz` readiness.
3. **Browser Preview Verification (When UI/Templates/CSS Change)**:
   - Launch `hugo server -s site -D --port 1313` and inspect the rendered pages in Antigravity's browser across desktop (`1440×900`) and mobile (`390×844`) viewports.
   - Confirm zero console errors and zero third-party network requests on initial load (verifying self-hosted fonts/assets and two-click video facades).
   - Verify sticky header translucency/contrast, `>= 44×44px` interactive touch targets, keyboard focus visibility, `de`/`en` switcher parity, and booking form inline validation + `aria-live` status updates.
   - Terminate the background `hugo server` process once verification completes.

---

## 3. Available Antigravity Workflows & Rules

- **Workspace Rules**: `.agent/rules/repo-invariants.md` (always-on guardrails).
- **Slash Workflows**:
  - `/verify` (`.agent/workflows/verify.md`) — Full CLI + browser verification checklist.
  - `/new-show` (`.agent/workflows/new-show.md`) — End-to-end checklist for adding a new show/act page in `de` + `en` with JSON-LD schema and `llms.txt` updates.
