# syntax=docker/dockerfile:1

FROM hugomods/hugo:exts AS hugo-builder
WORKDIR /src/site
COPY site/package.json site/package-lock.json ./
RUN npm ci
COPY site .
RUN hugo --minify --gc --panicOnWarning

FROM golang:1.24-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mailer ./cmd/mailer

FROM gcr.io/distroless/static-debian12:nonroot AS mailer-runtime
COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /out/mailer /mailer
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/mailer"]

FROM caddy:2-alpine AS web-runtime
COPY --from=hugo-builder /src/site/public /srv
COPY .config/Caddyfile.static /etc/caddy/Caddyfile
EXPOSE 8080
