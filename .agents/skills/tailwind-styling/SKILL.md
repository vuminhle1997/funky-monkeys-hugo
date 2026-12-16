---
name: tailwind-styling
description: Tailwind CSS architecture, visual identity tokens, responsive layout patterns, and Hugo integration rules.
---

# Tailwind CSS Styling Skill

## Core Rules

1. **CSS Entrypoint & Scanning**:
   - Keep `site/assets/css/main.css` clean. Use `@import "tailwindcss";` (Tailwind v4) or `@tailwind base; @tailwind components; @tailwind utilities;` (Tailwind v3).
   - Ensure Tailwind scans `site/layouts/**/*.html` and `site/content/**/*.md` so dynamic classes in shortcodes are never purged.
2. **Design Tokens & Brand Aesthetic**:
   - **Theme**: High-contrast, energetic stage aesthetic suited for an acrobatics & dance show crew (deep stage blacks/charcoals paired with vibrant spotlight accents).
   - Define semantic color tokens and font families via `@theme` (v4) or `tailwind.config.js` (v3)—avoid arbitrary hex codes (`bg-[#123456]`) scattered across templates.
   - Maintain WCAG AA contrast ratios (`>= 4.5:1` for body text).
3. **Component Discipline**:
   - Avoid excessive `@apply` chains. Keep styling in Hugo partials so components remain self-contained.
   - Reserve `@apply` strictly for Markdown prose typography (`.prose` overrides) and base form inputs.
4. **Motion & Performance**:
   - Prefer GPU-composited CSS transitions (`transform`, `opacity`) over JS-driven layout animations.
   - Respect `prefers-reduced-motion` (`motion-reduce:transition-none`, `motion-reduce:animate-none`).
