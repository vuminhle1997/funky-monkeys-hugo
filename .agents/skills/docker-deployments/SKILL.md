---
name: docker-deployment
description: Multi-stage Docker builds, minimal runtime images, Docker Compose orchestration, and reverse-proxy routing for Hugo + Go SMTP.
---

# Docker & Deployment Skill

## Core Rules

1. **Multi-Stage `Dockerfile`**:
   - **Stage 1 (`hugo-builder`)**: Uses `hugomods/hugo:exts` (or official Hugo Extended + Node/Tailwind binary) to compile `site/` into `/public` with `--minify --gc`.
   - **Stage 2 (`go-builder`)**: Uses `golang:1.23-alpine` with `CGO_ENABLED=0 GOOS=linux` to compile a static binary `/mailer` (`-ldflags="-s -w"`).
   - **Stage 3 (`runtime`)**: Uses `gcr.io/distroless/static-debian12:nonroot` (or `scratch` + `/etc/ssl/certs/ca-certificates.crt` + `tzdata`).
   - **CRITICAL**: Root CA certificates **must** be copied into the final image so outgoing TLS connections to external SMTP servers verify properly.
2. **Unified vs. Split Container Strategy**:
   - Either embed `/public` directly into the Go binary via `//go:embed` (serving static files + `/api/contact` from a single ~15 MB container) **or** serve `/public` from Caddy and proxy `/api/*` to the `mailer` container. Keep the pattern consistent with `docker-compose.yml`.
3. **Docker Compose Hardening**:
   - Run containers with `read_only: true`, `cap_drop: ["ALL"]`, and `security_opt: ["no-new-privileges:true"]`.
   - Define an explicit `healthcheck` hitting `/healthz` (`wget`/`curl` or a tiny `--healthcheck` flag built into the Go binary for distroless images).
   - Load secrets exclusively via `env_file: .env` (never commit `.env`; maintain `.env.example` with dummy keys).
