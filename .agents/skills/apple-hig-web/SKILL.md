---
name: apple-hig-web
description: Apple Human Interface Guidelines (HIG) adapted for responsive web interfaces—clarity, deference, depth, typography hierarchy, tactile touch targets, fluid motion, and dark-first spatial polish.
---

# Apple Human Interface Guidelines (HIG) for Web Skill

## Core Philosophy

Adapt Apple's foundational HIG pillars—**Clarity**, **Deference**, and **Depth**—to the web so the stage media, photography, and showreels of Funky Monkeys take center stage without UI clutter.

## Core Standards

### 1. Clarity & Information Hierarchy

- **One Primary Action per Viewport**: Every section or modal must have a single, unmistakable primary call-to-action (e.g., "Book a Show" / "Show anfragen"). Secondary links stay visually quiet.
- **Scannable Typographic Scale**:
  - Maintain clear visual contrast between display headlines, section titles, body copy, and captions (`clamp()` fluid sizing or clean Tailwind steps).
  - Keep body copy readable: `16px`–`18px` (`1rem`–`1.125rem`) minimum, `1.5`–`1.65` line height, and `60ch`–`72ch` max measure (`max-w-prose`) so text blocks never sprawl across wide desktop screens.
  - Use `tabular-nums` (`font-variant-numeric: tabular-nums`) for dates, show durations, pricing tiers, and statistics.
- **Plain, Direct Microcopy**: Label buttons with specific verbs ("Send Booking Request", not "Submit"). Surface inline validation messages directly beneath the offending input—never only in a distant banner.

### 2. Deference (Content Over Chrome)

- **Let Media Breathe**: Photography and performance video carry the emotional weight. Avoid heavy borders, drop shadows, or boxed cards around every element; use generous whitespace (`py-16` to `py-28`) and subtle tonal surface shifts to separate sections.
- **Translucent Materials (Glassmorphism with Restraint)**:
  - Sticky navigation bars and overlays may use subtle frosted translucency (`backdrop-blur-md bg-neutral-950/75 border-b border-white/10`), ensuring text legibility stays above WCAG AA contrast over any scrolling image underneath.
  - Always include a solid fallback surface for browsers or low-power modes where backdrop filters are disabled.

### 3. Depth & Spatial Layering

- **Consistent Elevation Model**: Distinguish base canvas, raised cards, sticky navigation, and modal sheets using subtle luminance steps and hairline borders (`border-white/10`) rather than harsh, muddy shadows.
- **Focus Containment in Modals & Drawers**: When opening a mobile menu, lightbox, or booking modal, dim the background layer, trap keyboard focus inside the active layer, allow dismissal via `Escape` and backdrop tap, and restore focus to the trigger element on close.

### 4. Ergonomics, Touch Targets & Input Polish

- **Minimum Hit Area**: Every interactive control (buttons, nav links, carousel arrows, close icons, form toggles) must have at least a `44px × 44px` (`min-h-11 min-w-11`) tappable hit area with at least `8px` spacing between adjacent targets.
- **Native-Feeling Forms**:
  - Set semantic `type` and `inputmode` attributes (`type="email"`, `type="tel"`, `type="date"`, `autocomplete="name"`, `autocomplete="email"`) so mobile OS keyboards adapt automatically.
  - Never disable pinch-to-zoom (`user-scalable=no` is forbidden).
  - Respect safe-area insets (`env(safe-area-inset-bottom)`) on fixed bottom bars or full-screen mobile drawers.

### 5. Fluid, Purposeful Motion

- **Spring-Like Responsiveness**: Interactions should feel immediate (`150ms`–`250ms` for micro-interactions; `300ms`–`450ms` for drawers/modals) with smooth deceleration curves (`cubic-bezier(0.22, 1, 0.36, 1)`).
- **Interruptible & Non-Blocking**: Never lock user scrolling or input while an entrance animation plays.
- **Reduced Motion Compliance**: Wrap decorative motion in `@media (prefers-reduced-motion: no-preference)` or Tailwind `motion-safe:` / `motion-reduce:` utilities so animations collapse to instant opacity fades when requested by the OS.
