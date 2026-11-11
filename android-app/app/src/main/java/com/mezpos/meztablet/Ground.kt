package com.mezpos.meztablet

/**
 * The ground a screen draws on, paper or night (docs/design/tokens.md,
 * ADR-425): every app puts it on its root as data-surface, "ink" for night.
 * The window behind the WebView, the WebView itself before a page paints, and
 * the bars a swipe brings in take it, so a kitchen at night shows no light
 * edge or flash (ADR-535).
 */
const val READ_SURFACE = "document.documentElement.dataset.surface || ''"

/** Whether evaluateJavascript's answer to [READ_SURFACE] names night: a JSON string, quoted, or null. */
fun isNight(answer: String?): Boolean = answer?.trim()?.removeSurrounding("\"") == "ink"
