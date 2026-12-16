---
name: harness-verification
description: Deterministic verification loop, lint gates, and repo hygiene rules so agents self-verify every change before finishing a task.
---

# Harness Engineering & Verification Skill

## Core Principles

Never declare a task complete based on code inspection alone. Run the deterministic verification pipeline matching every modified layer, fix all warnings/errors, and keep generated build output out of Git.

## 1. Protected & Generated Paths (Do Not Hand-Edit)

- `site/public/` — Generated Hugo build output (must stay in `.gitignore`).
- `site/resources/_gen/` — Hugo Pipes image/CSS cache (only commit if intentionally pinning processed assets).
- `.env` — Local secrets (never read, print, or commit; only edit `.env.example`).
- `go.sum` — Modify only via `go mod tidy`, never by hand.

## 2. Mandatory Verification Gate (`make check`)

Before concluding any change, run the relevant checks (or `make check` for full-stack changes):

1. **Hugo Build & Template Integrity**:
   ```bash
   hugo -s site --minify --gc --panicOnWarning --templateMetrics
   ```
