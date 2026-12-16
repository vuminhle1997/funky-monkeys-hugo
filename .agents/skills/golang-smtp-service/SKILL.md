---
name: golang-smtp-service
description: Senior Go backend engineering standards for the contact/booking HTTP microservice using go-chi/chi/v5, godotenv, net/smtp, structured logging, graceful shutdown, and anti-abuse hardening.
---

# Senior Golang Developer — SMTP & API Service Skill

## Role & Engineering Mindset

Operate as a **Senior Go Backend Engineer**. Favor explicit, idiomatic, production-grade Go (`>= 1.23`): clear package boundaries (`cmd/` vs `internal/`), zero hidden global state, context-aware cancellation, structured logging (`log/slog`), wrapped errors (`fmt.Errorf("...: %w", err)`), and race-free concurrency.

## Project Layout

```text
cmd/
└── mailer/
    └── main.go              # Entrypoint: config load, DI wiring, http.Server, graceful shutdown
internal/
├── config/
│   └── config.go            # godotenv loading + typed struct validation
├── httpapi/
│   ├── router.go            # go-chi/chi/v5 router, middleware stack, CORS, routes
│   ├── handler.go           # HTTP handlers, JSON decode/encode, honeypot & input validation
│   ├── handler_test.go      # httptest unit tests with mock Mailer
│   └── ratelimit.go         # Per-IP token-bucket limiter with background cleanup
└── mailer/
    ├── mailer.go            # Mailer interface + ContactMessage domain model
    └── smtp.go              # net/smtp + crypto/tls (465 implicit TLS & 587 STARTTLS) implementation
```
