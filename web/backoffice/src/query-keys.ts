// Reads that a save on one screen makes stale on another (Phase 19 Tasks
// 18a1 and 18b1). The menu editor's read carries the tax classes, whether an
// HSN code is needed and the till's photos; the tax settings' read lists the
// items still without an HSN code. Neither read goes stale by itself
// (staleTime Infinity), and each hears its notices only while its screen is
// open, so a save on one screen marks the other's read stale and it is read
// again when that screen next opens. One module, so the two hooks need not
// import each other.

/** The menu as the editor reads it (`GET /api/v1/menu/editor`). */
export const menuEditorKey = ["menu-editor"] as const;

/** The venue's tax profile and classes (`GET /api/v1/settings/tax`). */
export const taxKey = ["settings", "tax"] as const;

/** The venue's restores (`GET /api/v1/restores`, ADR-690): the dashboard's row and the notice on Tax and numbering read one. */
export const restoresKey = ["settings", "restores"] as const;
