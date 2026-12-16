---
name: hugo-templating
description: Standards and conventions for Hugo directory structure, layouts, partials, multilingual (DE/EN) content, image processing, and SEO/GEO metadata.
---

# Hugo Templating & Content Skill

## Core Rules

1. **Hugo Version & Modules**:
   - Target Hugo Extended (`>= 0.135.0`).
   - Configure Tailwind CSS via Hugo Pipes (`css.TailwindCSS` in Hugo v0.128+ or PostCSS pipeline) inside `site/layouts/partials/head.html` with `resources.Fingerprint` for cache busting.
2. **Template Hierarchy**:
   - `site/layouts/_default/baseof.html`: Master HTML5 shell (`<!doctype html>`, semantic `<header>`, `<main>`, `<footer>`).
   - `site/layouts/partials/`: Reusable UI blocks (`navbar.html`, `footer.html`, `hero.html`, `booking-form.html`, `seo-schema.html`).
   - `site/layouts/shortcodes/`: Content-authoring components (e.g., `video-embed.html`, `gallery.html`).
3. **Multilingual & i18n (DE / EN)**:
   - Support German (`de`, default) and English (`en`) via `site/hugo.toml` (`defaultContentLanguage = "de"`).
   - Never hardcode UI strings in templates; use `{{ i18n "key" }}` backed by `site/i18n/de.toml` and `site/i18n/en.toml`.
4. **Asset & Media Optimization**:
   - Store page-specific photos in Page Bundles (`site/content/shows/<slug>/index.md` + images) and global assets in `site/assets/`.
   - Always process raster images through Hugo Pipes (`.Resize` / `.Fill` + WebP conversion) and enforce explicit `width`, `height`, and `loading="lazy"` (except above-the-fold hero images, which use `fetchpriority="high"`).
5. **SEO & Structured Data**:
   - Every page must render canonical URLs, Open Graph tags, `hreflang` alternates, and JSON-LD (`PerformingGroup` / `Event` / `BreadcrumbList`) in `partials/seo-schema.html`.
