# The Funky Monkeys — Website & Booking Platform (`funky-monkeys-hugo`)

Production **Hugo Extended** static website (`site/`), **Tailwind CSS v4 + Motion + Three.js** frontend, **Go SMTP** booking microservice (`cmd/mailer/`, `internal/`), and **Caddy + Docker** runtime for [www.funky-monkeys.show](https://www.funky-monkeys.show/).

---

## 1. Prerequisites & Installation (macOS, Linux & Windows)

To build and lint the project locally, install **Hugo Extended** (`>= 0.145.0`), **Node.js** (`>= 20 LTS` for `site/package.json`), and **Go** (`>= 1.24`).

### macOS

#### Install Hugo Extended

- **Apple Silicon (recommended via Homebrew):**
  ```bash
  brew install hugo
  hugo version
  ```
- **Intel macOS (or if Homebrew tries to compile from source):**
  Download the official universal installer `.pkg` from the [Hugo GitHub Releases](https://github.com/gohugoio/hugo/releases/latest) (e.g., `hugo_0.172.3_darwin-universal.pkg`) and install it, or extract it via terminal:
  ```bash
  mkdir -p /tmp/hugo_pkg && curl -fsSL -o /tmp/hugo_pkg/hugo.pkg \
    "https://github.com/gohugoio/hugo/releases/download/v0.172.3/hugo_0.172.3_darwin-universal.pkg"
  pkgutil --expand-full /tmp/hugo_pkg/hugo.pkg /tmp/hugo_pkg/expanded
  sudo cp /tmp/hugo_pkg/expanded/Payload/hugo /usr/local/bin/hugo
  rm -rf /tmp/hugo_pkg
  hugo version
  ```

#### Install Node.js, Go & `site/package.json`

```bash
brew install node go golangci-lint
npm --prefix site ci
```

---

### Linux (Ubuntu / Debian / Arch / Fedora)

#### Install Hugo Extended

> **Important:** System `apt install hugo` packages are often outdated. Install the official **Extended** `.deb` or `.tar.gz` release from GitHub:

```bash
# Ubuntu / Debian (amd64)
curl -fsSL -o /tmp/hugo.deb \
  "https://github.com/gohugoio/hugo/releases/download/v0.172.3/hugo_extended_0.172.3_linux-amd64.deb"
sudo dpkg -i /tmp/hugo.deb && rm /tmp/hugo.deb
hugo version
```

Or via tarball on any Linux distro:

```bash
curl -fsSL "https://github.com/gohugoio/hugo/releases/download/v0.172.3/hugo_extended_0.172.3_linux-amd64.tar.gz" \
  | sudo tar -xz -C /usr/local/bin hugo
hugo version
```

#### Install Node.js, Go & `site/package.json`

```bash
# Install Node.js 22 LTS (e.g. via nvm or NodeSource) & Go 1.24+
# Optional Go linter:
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

# Install frontend dependencies from site/package.json (Tailwind v4, Motion, Three.js, linters)
npm --prefix site ci
```

---

### Windows (PowerShell)

#### Install Hugo Extended

- **Via Winget (built into Windows 11/10):**
  ```powershell
  winget install Hugo.Hugo.Extended
  ```
- **Via Scoop:**
  ```powershell
  scoop install hugo-extended
  ```
- **Via Chocolatey:**
  ```powershell
  choco install hugo-extended
  ```

Restart PowerShell and verify:

```powershell
hugo version
```

#### Install Node.js, Go & `site/package.json`

```powershell
winget install OpenJS.NodeJS.LTS
winget install GoLang.Go
# Optional Go linter:
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

# Install frontend dependencies from site/package.json
npm --prefix site ci
```

> **Note for Windows:** If `make` is not installed, you can install it via `winget install GnuWin32.Make` or run the underlying commands directly (`hugo -s site --minify --gc --panicOnWarning`, `npm --prefix site run lint`, `npm --prefix site run lint:html`, `go test -race ./...`).

---

## 2. Maintainer Guide (Adding & Updating Shows in Markdown)

No Strapi or external CMS is needed. All pages, shows, showacts, walking acts, FAQs, and SEO metadata live as plain Markdown files under `site/content/`:

- **German (Default `/`):** `site/content/de/`
- **English (`/en/`):** `site/content/en/`

### Updating Text or FAQs on an Existing Page

1. Open the matching `index.md` or `_index.md` (for example `site/content/de/walking-acts/the-show-waiters/index.md`).
2. Edit `seoTitle`, `description`, `lead`, specs (`duration`, `cast`, `stageSpace`, `occasions`), or the `faqs:` list in the YAML front matter (`--- ... ---`).
   - Any Q&A listed under `faqs:` automatically renders visibly on the page **and** emits matching `FAQPage` JSON-LD structured data.
3. Keep `translationKey` identical between the German and English page so `hreflang` and the `DE/EN` header switcher stay linked.

### Replacing Photos in a Page Bundle

- Drop high-resolution `.jpg` or `.png` images directly into the page folder (e.g., `site/content/de/shows/groove/hero.jpg`) or replace the global images in `site/assets/images/`.
- Hugo Pipes automatically resizes images into responsive WebP `srcset` (`640w`, `1024w`, `1600w`) and `1200×630` Open Graph images.

### Creating a New Show or Landing Page

```bash
hugo new -s site --kind showacts de/showacts/mein-neuer-act/index.md
hugo new -s site --kind showacts en/showacts/my-new-act/index.md
```

Also remember to add the new URL to `site/static/llms.txt` if it is a core commercial offering.

### Enabling GA4 Analytics

1. Open `site/hugo.toml` and set `ga4MeasurementId = "G-XXXXXXXXXX"`.
2. Zero tracking scripts load by default; GA4 activates only after a visitor accepts statistics in the DSGVO opt-in banner and automatically tracks `generate_lead` on booking submissions.

---

## 3. Local Development, Formatting & Mandatory Linting

| Command                              | What it runs                                                                                                          |
| :----------------------------------- | :-------------------------------------------------------------------------------------------------------------------- |
| `hugo server -s site -D --port 1313` | Local live-reloading Hugo dev server (`http://localhost:1313`)                                                        |
| `DRY_RUN=true go run ./cmd/mailer`   | Local Go SMTP booking API (`http://localhost:8080/healthz`)                                                           |
| `make format`                        | Auto-formats JS/CSS/JSON/YAML/MD with **Prettier** and Go with **`gofmt -s`**                                         |
| `make lint`                          | Runs **Prettier**, **ESLint**, **Stylelint**, **HTMLHint**, **`gofmt`**, **`go vet`**, and **`golangci-lint`**        |
| `make check`                         | Full verification gate: Hugo strict build + JSON-LD + HTMLHint + Prettier + ESLint + Stylelint + Go lint & race tests |
| `make docker-check`                  | Validates `docker-compose.yml`, builds containers, and probes `/healthz`                                              |

All checks in `make check` plus `golangci-lint` also run automatically in GitHub Actions (`.github/workflows/ci.yml`) on every push and pull request.

---

## 4. Deployment Behind an External Caddy Container

`docker-compose.yml` does **not** bind host ports `80` or `443`. Instead, both containers attach to your external Caddy Docker network (`CADDY_NETWORK`, default `caddy`):

- **`funky-monkeys-web:8080`** — Internal HTTP-only Hugo static server (`.config/Caddyfile.static`)
- **`funky-monkeys-mailer:8080`** — Stateless Go SMTP booking API (`/api/contact`, `/healthz`)

Copy or import `.config/Caddyfile` into your external Caddy container so Caddy terminates TLS, redirects `funky-monkeys.de` / `www.funky-monkeys.de` / `funky-monkeys.show` via `301` to `https://www.funky-monkeys.show`, and reverse-proxies `/*` to `funky-monkeys-web:8080` and `/api/*` + `/healthz` to `funky-monkeys-mailer:8080`.

### Publishing & Pulling Tagged Releases (GHCR)

Pushing a semantic version tag (`v*.*.*`) or publishing a GitHub Release triggers `.github/workflows/release.yml`, which runs `make check` and pushes multi-arch (`linux/amd64`, `linux/arm64`) images to `ghcr.io/<owner>/funky-monkeys-web` and `ghcr.io/<owner>/funky-monkeys-mailer`:

```bash
git tag v1.0.0
git push origin v1.0.0
```

On the production server (with `GHCR_OWNER` and `IMAGE_TAG=1.0.0` in `.env`):

```bash
docker compose pull
docker compose up -d
```
