// The page as a home-screen app (ADR-423): what Add to Home Screen on an
// iPad, or Install on Android's Chrome, takes from it. The till's is in
// index.html. The kitchen display is served the same page at /kitchen, so it
// swaps in its own at boot, before anything is drawn, as it does its surface.
// The mez app for Android tablets reads none of it.

/** Which of the terminal's apps the page is. */
export type HomeApp = "till" | "kitchen";

/** The page's surface (tokens.md, Surfaces): paper, or espresso night. */
export type Surface = "paper" | "ink";

export interface HomeScreen {
  /** The web app manifest, in the bundle's public files. */
  readonly manifest: string;
  /** The name under the icon. */
  readonly title: string;
  /** The colour of the browser's bars around the page. */
  readonly themeColor: string;
  /** How iOS draws its status bar over a home-screen app. */
  readonly statusBar: "default" | "black";
}

/** Each surface's canvas, as tokens.css has them: parchment and night. */
export const canvas: Readonly<Record<Surface, string>> = { paper: "#F8F3E9", ink: "#241C17" };

/** How iOS draws its status bar over [surface]: dark on paper, light on night. */
const statusBarOf = (surface: Surface): HomeScreen["statusBar"] => (surface === "ink" ? "black" : "default");

/** What the page is as a home-screen app, for [app] on [surface]. */
export function homeScreenOf(app: HomeApp, surface: Surface): HomeScreen {
  const kitchen = app === "kitchen";
  return {
    manifest: kitchen ? "/kitchen.webmanifest" : "/till.webmanifest",
    title: kitchen ? "mez Kitchen" : "mez Till",
    themeColor: canvas[surface],
    statusBar: statusBarOf(surface),
  };
}

/** The tags of index.html's head this writes, by selector. */
export const headTags = {
  manifest: 'link[rel="manifest"]',
  theme: 'meta[name="theme-color"]',
  title: 'meta[name="apple-mobile-web-app-title"]',
  statusBar: 'meta[name="apple-mobile-web-app-status-bar-style"]',
} as const;

/** The part of the document this changes. */
export interface HeadTags {
  querySelector(selector: string): { setAttribute(name: string, value: string): void } | null;
}

/** Writes [screen] onto the page's head. */
export function applyHomeScreen(doc: HeadTags, screen: HomeScreen): void {
  doc.querySelector(headTags.manifest)?.setAttribute("href", screen.manifest);
  doc.querySelector(headTags.theme)?.setAttribute("content", screen.themeColor);
  doc.querySelector(headTags.title)?.setAttribute("content", screen.title);
  doc.querySelector(headTags.statusBar)?.setAttribute("content", screen.statusBar);
}

/** The document, as far as [paintSurface] needs it. */
export interface SurfaceDoc extends HeadTags {
  readonly documentElement: { readonly dataset: Record<string, string | undefined> };
}

/**
 * Puts the page on [surface], and the bars around it with it: the theme
 * colour and iOS's status bar. Only the colours: the kitchen's board is
 * also drawn on a till, whose manifest and name stay the till's.
 */
export function paintSurface(doc: SurfaceDoc, surface: Surface): void {
  doc.documentElement.dataset.surface = surface;
  doc.querySelector(headTags.theme)?.setAttribute("content", canvas[surface]);
  doc.querySelector(headTags.statusBar)?.setAttribute("content", statusBarOf(surface));
}
