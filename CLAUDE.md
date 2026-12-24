# OpenBee — Project Instructions

## Design System

The web UI (`web/src`) has its own component library in `web/src/components/arc/`. It began as a copy of Arc (uiarc.dev) but no longer follows it, so never pull items from uiarc.dev: edit these components in place, or add new ones there on the same tokens. The design tokens live in `web/src/components/arc/foundation.css`, and their values mirror the desktop's `desktop/internal/theme/tokens.go`. Use an existing component before writing UI, and style with semantic tokens (`--background`, `--surface`, `--sidebar`, `--selected`, `--foreground`, `--text-secondary`, `--border`, `--accent`, `--ink`, `--link`, `--success`, `--warning`, `--danger`) instead of raw colors. `--accent` is ink, not a hue; blue `--link` is only for links and focus, and orange `--brand` only for the Bee and branding.

### Border radius (STRICT)

The web and the native desktop share one **compact radius scale**. Never hard-code a radius.

| Web token | Tailwind | Desktop constant | Value | Use |
| --- | --- | --- | --- | --- |
| `--radius-control` | `rounded-control` | `RadiusControl` | 10px | Buttons, inputs, rows |
| `--radius-panel` | `rounded-panel` | `RadiusPanel` | 14px | Menus, popovers |
| `--radius-surface` | `rounded-surface` | `RadiusSurface` | 20px | Dialogs, drawers, multi-line composer |
| `--radius-tile` | `rounded-tile` | `RadiusTile` | 12px | Cards in panels and lists |
| `--radius-inset` | `rounded-inset` | `RadiusInset` | 8px | Code blocks and nested surfaces |
| `--radius-bubble` / `--radius-bubble-join` | `rounded-bubble` / `rounded-bubble-join` | `RadiusBubble` / `RadiusBubbleJoin` | 16px / 6px | Chat bubbles; joined corners of grouped messages |
| `--radius-pill` | `rounded-full` | `RadiusPill` | 9999px | Pills, badges, avatars, single-line composer |

- **Nested corners are concentric:** an inner surface uses a smaller token than its container. Never repeat the outer radius on an inner surface.
- ❌ **Do NOT use:** the Tailwind radius scale (`rounded-sm`, `rounded-md`, `rounded-lg`, `rounded-xl`, `rounded-2xl`, `rounded-3xl`, `rounded-4xl`), raw radii (`border-radius: 12px`, `rounded-[10px]`), or a one-off radius that overrides a shared component's own.
- ✅ **Use:** `var(--radius-*)` in CSS modules, the Tailwind classes above, or `rounded-none` on the web; the constants in `desktop/internal/theme/metrics.go` on the desktop. `pnpm lint` enforces the web rule.

## Code Style

### Comments (STRICT)

Do **not** write code comments. The only exception is a comment the code needs to run (e.g. `//go:build`, `//go:embed`, `//go:generate`, `// @ts-expect-error`, `// eslint-disable-next-line`, shebangs).

### Language

Prefer **English** for all text in code — identifiers, strings, log and error messages, test names. The only exception is user-facing text in i18n locale files.

## Changelog

Each `CHANGELOG.md` entry must be **at most 10 words** and written in **English**.
