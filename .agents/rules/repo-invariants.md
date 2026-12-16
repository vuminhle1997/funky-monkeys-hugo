---
trigger: always_on
---

# Funky Monkeys Repo Invariants

- **Canonical Instructions**: Follow `AGENTS.md` and load matching `.agents/skills/<skill>/SKILL.md` files before editing any subsystem.
- **Protected Paths**: Never read or edit `.env`, and never hand-edit generated output in `site/public/` or `site/resources/_gen/`.
- **Frontend Stack**: Hugo Extended + Tailwind CSS + vanilla JS only. Never introduce React, Vue, or external Google Fonts/tracker CDNs (GDPR/DSGVO compliance).
- **Backend Stack**: Go (`>= 1.23`) with `go-chi/chi/v5`, `joho/godotenv`, and stdlib `net/smtp` + `crypto/tls`.
- **Verification Gate**: Before finishing any task, run `make check` (`hugo -s site --minify --gc --panicOnWarning`, JSON-LD validation, `gofmt`, `go vet`, `go test -race ./...`) and confirm zero errors or warnings.
