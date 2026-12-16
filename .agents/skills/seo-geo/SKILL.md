---
name: seo-geo
description: Technical SEO and Generative Engine Optimization (GEO) standards for Hugo—structured JSON-LD entities, multilingual hreflang, llms.txt, AI crawler rules, and citation-ready content architecture.
---

# SEO & Generative Engine Optimization (GEO) Skill

## Goal

Ensure `funky-monkeys-hugo` ranks cleanly in traditional search engines (Google, Bing) **and** gets accurately retrieved, understood, and cited by AI answer engines (ChatGPT Search, Perplexity, Google AI Overviews, Claude) for queries like _"acrobatics show act Berlin"_, _"Showgruppe buchen Deutschland"_, or _"corporate event entertainment Berlin"_.

---

## Part A: Technical & Multilingual SEO

### 1. URLs, Canonicals & Multilingual `hreflang` (DE / EN)

- Enforce clean, descriptive, lowercase kebab-case URLs (`permalinks` in `site/hugo.toml`), avoiding query-string variations.
- Render an absolute `<link rel="canonical" href="{{ .Permalink }}">` on every indexable page.
- On multilingual pages (`de` default, `en` secondary), emit bidirectional `<link rel="alternate" hreflang="...">` tags for every translation (`de`, `en`) plus `hreflang="x-default"` pointing to the primary German canonical URL.
- Exclude utility or legal-only endpoints (`/404.html`, `/api/*`, thank-you states) from indexing via `<meta name="robots" content="noindex, nofollow">` and omit them from `sitemap.xml`.

### 2. Metadata & Open Graph / Social Cards

- **Title Tags**: Unique per page, `50`–`60` characters, front-loading the primary entity and intent (e.g., `Funky Monkeys — Acrobatics & Dance Show Act in Berlin`).
- **Meta Descriptions**: Unique per page, `135`–`155` characters, summarizing the act, locations served, and booking CTA without keyword stuffing.
- **Open Graph & Twitter Cards**: Emit `og:title`, `og:description`, `og:type`, `og:url`, `og:locale` (`de_DE` / `en_US`), and a `1200×630` `og:image` processed via Hugo Pipes on every page.

### 3. Rich Schema.org JSON-LD (`site/layouts/partials/seo-schema.html`)

- Embed valid, graph-linked JSON-LD (`@context: "https://schema.org"`) tailored to the page type:
  - **Site-wide / Homepage**: `PerformingGroup` (name, alternateName, description, url, logo, image, `foundingLocation` / `areaServed` including Berlin, Germany, and DACH/Europe, `genre` such as Acrobatics, Breakdance, Contemporary Stage Show, `sameAs` links to Instagram/YouTube/Vimeo, and `contactPoint` for bookings).
  - **Show / Act Pages**: `CreativeWork` / `PerformanceRole` or `Service` describing show duration, cast size, technical requirements, and event suitability (corporate galas, festivals, TV, brand launches).
  - **Public Tour / Showcase Dates**: `Event` schema with `startDate`, `location` (`Place` + `PostalAddress`), `performer`, and `eventStatus`.
  - **Booking & Logistics Pages**: `FAQPage` schema mirroring visible on-page Q&As (technical rider, stage dimensions, travel radius, lead time).
  - **Inner Pages**: `BreadcrumbList` matching the visible breadcrumb trail.

### 4. Crawlability & Sitemaps

- Generate a clean `sitemap.xml` via Hugo's built-in sitemap template, including `<xhtml:link rel="alternate" hreflang="...">` entries and accurate `<lastmod>` timestamps sourced from Git/front matter.
- Maintain `site/static/robots.txt` declaring the absolute `Sitemap:` URL and explicitly permitting legitimate search and AI search crawlers (`Googlebot`, `Bingbot`, `OAI-SearchBot`, `PerplexityBot`, `Claude-SearchBot`) on public content while disallowing `/api/`.

---

## Part B: Generative Engine Optimization (GEO)

### 1. Entity Disambiguation & Lead-Paragraph Fact Density

- LLMs extract entities from the opening 100 words of a page. Start every core page (`Home`, `Shows`, `About`, `Booking`) with a crisp, factual **entity-anchoring lead paragraph** stating **who** Funky Monkeys are, **what** disciplines they perform (acrobatics, dance, physical theatre), **where** they are based (Berlin, Germany), and **who** books them (corporate events, galas, festivals, TV productions).
- Use consistent entity naming across all pages, JSON-LD, and `sameAs` profiles—avoid vague marketing slogans in place of concrete nouns.

### 2. Citation-Ready Content Structure (Answer Blocks)

- Structure key sections so AI retrieval engines can lift self-contained facts cleanly:
  - **Question-framed `<h2>`/`<h3>` headings** for common booker queries (e.g., _"How long is a typical Funky Monkeys stage show?"_, _"What stage dimensions and technical setup are required?"_).
  - **Direct-answer opening sentences** (40–60 words) immediately beneath each heading, followed by bulleted specs or structured comparison tables (show formats, durations, cast sizes, indoor/outdoor suitability).
  - **Verifiable Social Proof**: Include named client references, festival appearances, TV credits, and concrete metrics (e.g., years active, countries performed in, custom choreography turnaround) rather than unsubstantiated superlatives.

### 3. Machine-Readable AI Manifest (`site/static/llms.txt` & `llms-full.txt`)

- Maintain a curated `/llms.txt` at the site root (following the `llms.txt` specification) written in clean Markdown:
  - H1 project/group title + concise 2-sentence summary block (`> ...`).
  - Categorized links with 1-line factual descriptions pointing to canonical pages (`Shows & Acts`, `Technical Rider & Specs`, `Booking & Contact`, `Press Kit`, `DE / EN` versions).
  - Explicit booking contact details and location coverage so AI assistants answering _"How do I book Funky Monkeys?"_ cite accurate details without hallucinating.

### 4. Internal Linking & Semantic Anchors

- Cross-link show pages, case studies/references, and the booking form using descriptive anchor text (`"LED & Acrobatics Gala Show"` rather than `"Read more"` or `"Click here"`).
- Ensure every indexable page is reachable within 2 clicks from the homepage and listed in `llms.txt`.
