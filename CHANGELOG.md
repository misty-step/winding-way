# Changelog

## Unreleased

- Discover, Nearby, Paths and Saved can open in place in modern browsers. Regional filters keep their position, and a failed Saved request can be retried without reloading.
- Return visits reuse versioned scripts, styles, illustrations and fonts. The external Sentry loader waits for a browser error.
- The guide’s promises, visual references, automated checks and scheduled visitor walks now live in `intent/` and `automations/`.

## v1.1.0 — 2026-12-20

- Publish standalone Privacy Policy and Terms of Service pages linked from every footer. Families can check what stays on their device, how shared links work and how to request deletion.
- Emit the same Winding Way service name, semantic version and commit at `/healthz`, `/api/health` and `/version.json` without changing the existing Worker or domains.

## v1.0.1 — 2026-12-19

- **Theme switcher (`web/app.js`, `web/styles.css`):** Replaced the 3-step `system → light → dark` click cycle with an OS-aware one-tap toggle that displays the target mode icon (moon on light pages, sun on dark pages) and disables color transitions for a single repaint frame so every control switches synchronously on the first click.
- **Scoped collection search (`web/discover.html`, `web/discover.js`, `web/discover.css`):** Preserved the active collection (and active local region under `Local picks`) while searching, added live match counts with explicit `Search all resources (N)` and `Clear search` actions, and kept query terms across explicit widen actions.
- **Grounded footer shell (`web/styles.css`, `web/saved.css`):** Moved the document layout to a `min-height: 100dvh` flex column with `main` filling viewport height below the header so the footer stays below the fold on sparse views such as `/saved/` and `/404.html`.
- **390px phone ergonomics (`web/discover.css`, `web/styles.css`, `web/browse.js`, `web/site.html`):** Switched mobile topic filters to a roomy 2-row flex-wrap chip group, compacted `/nearby/` and `Local picks` region links into a single-row scrollable rail with auto-scrolled active selection, added a crisp lower border/shadow and inset underline on the sticky mobile nav, framed row bookmark controls as 44×44px touch targets, and aligned `/paths/` copy and saved-list links with saved item count.
- **Release identity (`site.go`, `site_test.go`, `DESIGN.md`):** Bumped release version to `1.0.1`, updated `DESIGN.md`, and added template/CSS assertions.
