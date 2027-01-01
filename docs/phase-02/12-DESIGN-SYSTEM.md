# 12 — Design System & Accessibility

**Single Source of Truth:** `packages/design-tokens/src/tokens.css`  
**Automated Check:** `pnpm contrast:check` — **29 / 29 WCAG 2.2 AA pairs PASS**

## Color Corrections Applied
- Adjusted light `--fg-muted` from `#667085` to `#5D6678` to maintain >= 5.24:1 contrast across `#FFFFFF`, `#F7F8FA`, and `#F2F4F7`.
- Fixed dark sidebar foreground tokens (`--sidebar-fg: #CDD5DF` / `#E4E7EC`) so navigation labels maintain >= 12.94:1 contrast against `--sidebar-bg` (`#101828` light chrome, `#080F1C` dark chrome).
- Adjusted light `--color-critical` to `#B42318` (6.57:1 on white) and dark semantic accents (`#4ADE80`, `#FBBF24`, `#FB7185`, `#60A5FA`) to exceed 6.40:1 on `#111B2E`.

## Typography (Locally Bundled via Fontsource, OFL)
- Latin UI: **Inter** (400/500/600/700)
- Hindi: **Noto Sans Devanagari** (400/500/600) with `line-height: 1.65` on `[lang="hi"]`
- Punjabi: **Noto Sans Gurmukhi** (400/500/600) with `line-height: 1.65` on `[lang="pa"]`
- Code & IDs: **JetBrains Mono** (400/500)
- Numeric alignment: `.tabular-nums` (`font-variant-numeric: tabular-nums`) on KPIs, dates, percentages, and counts.

## Layout & Spacing
- 8-point scale (`4px` to `96px`)
- Desktop expanded sidebar `248px`, collapsed `72px`, topbar `64px`
- Responsive drawer navigation below `lg` breakpoint; Kanban board and data tables scroll internally to prevent horizontal page overflow.
- Supports `prefers-reduced-motion` and explicit user Reduced Motion toggle.
- Keyboard-first Kanban alternative: every card provides `Prev` / `Next` buttons so drag-and-drop is never required on keyboard or touch devices.

## Reusable Component Library (`apps/web/src/components/ui/`)
`Button`, `IconButton`, `Label`, `Input`, `Textarea`, `Select`, `FieldError`, `Switch`, `Badge`, `Card`, `Alert`, `Avatar`, `ProgressBar`, `Skeleton`, `Separator`, `EmptyState`, `ErrorState`, `Modal`, `Drawer`, `Tabs`.

Showcase route: `/showcase`.
