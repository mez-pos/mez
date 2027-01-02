// Tailwind preset shared by all three apps. Every value is a CSS variable from
// tokens.css; a hex value in this file is a bug. See docs/design/tokens.md.
//
// Colours, font sizes, radii and shadows *replace* Tailwind's defaults rather
// than extending them, so `bg-red-500`, `text-xs` and `rounded-lg` do not
// exist and cannot slip in. Colour classes name roles (`bg-raised`,
// `text-accent`), which resolve per [data-surface], never paper or night hexes.
//
// Spacing is left as Tailwind's native scale, so nothing written before
// breaks; new work uses 4, 8, 12, 16, 24 and 32 (tokens.md, "Spacing"),
// enforced by review.
//
// Each app's index.css loads this with `@config`, Tailwind v4's bridge to a
// JS config. `satisfies Config` means a misspelt theme key fails `tsc`.

import type { Config } from "tailwindcss";

const v = (name: string): string => `var(--${name})`;

const preset = {
  theme: {
    colors: {
      transparent: "transparent",
      current: "currentColor",
      inherit: "inherit",

      canvas: v("canvas"),
      chrome: v("chrome"),
      raised: { DEFAULT: v("raised"), high: v("raised-high") },
      sunken: v("sunken"),
      // A selected row that is not the screen's choice in ink.
      selected: v("selected"),

      fg: {
        DEFAULT: v("fg"),
        2: v("fg-2"),
        3: v("fg-3"),
        muted: v("fg-muted"),
        faint: v("fg-faint"),
        heading: v("fg-heading"),
      },

      line: {
        DEFAULT: v("line"),
        soft: v("line-soft"),
        strong: v("line-strong"),
        // A field's edge, found by it alone on a white card: 3:1 (TECH-33, ADR-528).
        field: v("line-field"),
      },

      // The focus outline of everything pressable (TECH-12, ADR-403): use
      // focusButton from web/shared/ui/focus.ts rather than this alone.
      focus: v("focus-ring"),

      accent: {
        DEFAULT: v("accent"),
        hover: v("accent-hover"),
        fg: v("accent-fg"),
        text: v("accent-text"),
      },

      // Mustard asks: a guest request, Waiting, New, the unsent count. `fg` is
      // text on the solid fill (ink); `text` is mustard as text; `tint` a pill.
      highlight: {
        DEFAULT: v("highlight"),
        fg: v("highlight-fg"),
        text: v("highlight-text"),
        tint: v("highlight-tint"),
      },
      // The logo's arches and wordmark; its top is `highlight`.
      logo: v("logo-ink"),

      // Status chips: a background, border and text per tone. See tokens.md.
      chip: Object.fromEntries(
        (["neutral", "success", "warning", "danger", "info"] as const).map((tone) => [
          tone,
          { bg: v(`chip-${tone}-bg`), border: v(`chip-${tone}-border`), fg: v(`chip-${tone}-fg`) },
        ]),
      ),

      success: {
        DEFAULT: v("status-success"),
        // Text on the solid green of a table paid in full (TBS-24): white on paper, ink at night.
        fg: v("success-fg"),
      },
      warning: v("status-warning"),
      danger: {
        DEFAULT: v("status-danger"),
        fill: v("danger-fill"),
        // Text on the solid fill: white on both surfaces.
        fg: v("danger-fg"),
        tint: v("danger-tint"),
        "tint-hover": v("danger-tint-hover"),
        line: v("danger-line"),
      },
      info: v("status-info"),
      neutral: v("status-neutral"),

      // A chart's series, in order (tokens.md, "Charts").
      series: { 1: v("series-1"), 2: v("series-2"), 3: v("series-3"), 4: v("series-4"), 5: v("series-5"), 6: v("series-6") },

      // A state's rule: an outlined chip's line, a kitchen card's edge and the line under its head.
      rule: {
        success: v("rule-success"),
        warning: v("rule-warning"),
        danger: v("rule-danger"),
        info: v("rule-info"),
        neutral: v("rule-neutral"),
      },
    },

    fontFamily: {
      sans: v("font-sans"),
      // Geist Mono: the receipt and KOT previews, nothing else. Numbers need
      // no face of their own: every root sets tabular figures. The retired
      // faces, serif, mono and script, are gone with their last call sites
      // (TECH-36, ADR-528).
      receipt: v("font-receipt"),
    },

    fontSize: {
      meta: [v("text-meta"), { letterSpacing: v("tracking-meta") }],
      sm: v("text-sm"),
      base: v("text-base"),
      lg: v("text-lg"),
      xl: v("text-xl"),
      title: v("text-title"),
      total: v("text-total"),
      // The daily number where it names a ticket: the rail's head, the paid panel.
      number: v("text-number"),
      // The rail's head, held at Regular in a rail of fixed px (Task 22a).
      "head-number": v("text-head-number"),
      "head-xl": v("text-head-xl"),
      "head-title": v("text-head-title"),
      kitchen: v("text-kitchen"),
      display: v("text-display"),
      // A kitchen ticket's own sizes, by the display's Ticket size (ADR-752).
      "ticket-name": v("ticket-name"),
      "ticket-timer": v("ticket-timer"),
      "ticket-dish": v("ticket-dish"),
      "ticket-sub": v("ticket-sub"),
      "ticket-state": v("ticket-state"),
      "ticket-meta": v("ticket-meta"),
      "ticket-act": v("ticket-act-text"),
    },

    borderRadius: {
      none: v("radius-none"),
      DEFAULT: v("radius"),
      tight: v("radius-tight"),
      button: v("radius-button"),
      card: v("radius-card"),
      sheet: v("radius-sheet"),
      pill: v("radius-pill"),
      round: v("radius-round"),
      // What is inside a kitchen ticket: its chips, its boxes, its timer's fill (ADR-752).
      ticket: v("ticket-radius"),
    },

    // One hairline and one shadow for a card, one for a sheet; each resolves per surface.
    boxShadow: {
      none: "none",
      rest: v("shadow-rest"),
      card: v("shadow-card"),
      modal: v("shadow-modal"),
    },

    extend: {
      // A title's weight, 650 (tokens.md, Scale): titles are a weight, not a face.
      fontWeight: { title: "650" },
      // And its tracking, -0.01em, which the retired serif class carried for
      // the till's titles (ADR-528).
      letterSpacing: { title: v("tracking-title") },
      spacing: {
        tap: v("tap-min"),
        charge: v("tap-charge"),
        "tap-gap": v("tap-gap"),
        // Fluid layout widths (tokens.md, "Layout"): w-side, w-rail, w-panel,
        // w-aside; the floors of the register's and the kitchen's
        // auto-fill grids, minmax(var(--tile), 1fr) and minmax(var(--ticket), 1fr).
        side: v("side"),
        rail: v("rail"),
        panel: v("panel"),
        aside: v("aside"),
        tile: v("tile"),
        ticket: v("ticket"),
        // The rest of a kitchen ticket's sizes (ADR-752): its row, its button, its tick box, its quantity and its paddings.
        "ticket-row": v("ticket-row"),
        "ticket-act": v("ticket-act"),
        "ticket-box": v("ticket-box"),
        "ticket-qty": v("ticket-qty"),
        "ticket-pad": v("ticket-pad"),
        "ticket-row-pad": v("ticket-row-pad"),
        "ticket-gap": v("ticket-gap"),
      },
      // A ticket that lands (tokens.md, "A kitchen card"; EK-8, ADR-594): its mustard frame held, then faded,
      // once. Opacity alone, so it plays where motion is reduced. Its length is LAND_MS's floor (kitchen-logic.ts).
      // A change not yet seen (ADR-446): its chip asks again and again, and never so faint that its word is under
      // 4.5:1 on any band, night or paper, where Tailwind's own pulse fades to half (KDS-52, ADR-765).
      keyframes: {
        ask: { "0%, 100%": { opacity: "1" }, "50%": { opacity: "0.8" } },
        land: { "0%, 50%": { opacity: "1" }, "100%": { opacity: "0" } },
      },
      animation: {
        ask: "ask 1.2s ease-in-out infinite",
        land: "land 3s ease-in both",
      },
    },
  },
} satisfies Config;

export default preset;
