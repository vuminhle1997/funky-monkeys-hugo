---
name: modern-web-guidance
description: Modern web engineering standards covering Core Web Vitals, semantic HTML5, WCAG 2.2 AA accessibility, progressive enhancement, privacy-first analytics, and HTTP security headers.
---

# Modern Web Guidance Skill

## Core Standards

### 1. Semantic HTML5 & Document Structure

- Use landmark elements properly: `<header>`, `<nav aria-label="...">`, `<main id="main-content">`, `<section>`, `<article>`, and `<footer>`.
- Enforce a strict single `<h1>` per page and sequential heading levels (`h1` → `h2` → `h3`) without skipping ranks for visual sizing.
- Use `<button>` for actions/toggles and `<a href="...">` for navigation—never attach click handlers to `<div>` or `<span>`.

### 2. Accessibility (WCAG 2.2 Level AA)

- **Keyboard Navigation**: Every interactive widget (mobile drawer, video modal, FAQ accordion, language switcher, contact form) must be operable via `Tab`, `Shift+Tab`, `Enter`, `Space`, and `Escape`.
- **Visible Focus Rings**: Never remove `:focus-visible` outlines without providing a high-contrast custom ring (`focus-visible:outline-2 focus-visible:outline-offset-2`).
- **ARIA Discipline**: Prefer native HTML semantics first (`<dialog>`, `<details>/<summary>`, `<label for="...">`). When custom ARIA is required (`aria-expanded`, `aria-controls`, `aria-live="polite"` for async form status), keep state attributes synchronized in JS.
- **Alternative Text**: Provide descriptive `alt` text for meaningful performance photos and `alt=""` with `aria-hidden="true"` for purely decorative textures or icons.

### 3. Core Web Vitals & Asset Delivery (LCP, INP, CLS)

- **LCP (Largest Contentful Paint ≤ 2.5s)**:
  - Preload or prioritize the hero image/poster (`fetchpriority="high"`, `loading="eager"`, `decoding="async"`).
  - Serve responsive `srcset` and `sizes` in modern formats (`AVIF` / `WebP` with JPEG fallback via Hugo Pipes).
- **CLS (Cumulative Layout Shift ≤ 0.05)**:
  - Always declare explicit `width` and `height` attributes (or `aspect-[...]` containers) on all `<img>`, `<video>`, and `<iframe>` embeds.
  - Preload critical self-hosted WOFF2 fonts and use `font-display: swap` with matched fallback metrics to prevent layout jumps.
- **INP (Interaction to Next Paint ≤ 200ms)**:
  - Keep the main thread lean: zero heavy runtime bundles, defer non-critical scripts (`<script defer>`), and avoid long synchronous tasks on user input.

### 4. Progressive Enhancement & Resilient Forms

- Ensure all core content (show descriptions, gallery photos, contact details) renders in pure server-built HTML without requiring client-side JavaScript.
- Enhance the booking/contact form with `fetch()` JSON submission, explicit loading states (`disabled` + `aria-busy="true"`), network-error recovery preserving user input, and accessible `aria-live` confirmation/error announcements.
- Lazy-load third-party embeds (YouTube/Vimeo showreels, maps) behind a lightweight click-to-load facade so external trackers and scripts never block initial page load or violate GDPR prior to consent.

### 5. Security, Privacy & Web Hygiene

- **Zero Unconsented Tracking**: Self-host fonts and assets locally in `site/assets/` or `site/static/` (GDPR compliance in Germany/EU—never load Google Fonts CDN directly at runtime).
- **Security Headers (enforced in Caddy / reverse proxy)**:
  - Strict `Content-Security-Policy` (`default-src 'self'`, explicit allowlists for media/frames)
  - `Strict-Transport-Security` (HSTS)
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: strict-origin-when-cross-origin`
  - `Permissions-Policy` disabling unused hardware APIs (`camera=(), microphone=(), geolocation=()`).
