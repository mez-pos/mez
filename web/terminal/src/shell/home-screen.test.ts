import { describe, expect, it } from "vitest";
import { applyHomeScreen, canvas, headTags, homeScreenOf, paintSurface, type SurfaceDoc } from "./home-screen";
import html from "../../index.html?raw";
import tokensCss from "../../../shared/tokens.css?raw";

// The public files as text, and the icons as their bytes, by their path from
// the bundle's root: the app's own types have no Node.
const texts = import.meta.glob("../../public/*.webmanifest", { query: "?raw", import: "default", eager: true }) as Record<string, string>;
const icons = import.meta.glob("../../public/icons/*.png", { query: "?inline", import: "default", eager: true }) as Record<string, string>;
const publicPath = (path: string) => `../../public${path}`;

interface Manifest {
  id: string;
  name: string;
  short_name: string;
  start_url: string;
  scope: string;
  display: string;
  background_color: string;
  theme_color: string;
  icons: { src: string; sizes: string; type: string; purpose: string }[];
}
function manifest(path: string): Manifest {
  const text = texts[publicPath(path)];
  expect(text, path).toBeDefined();
  return JSON.parse(text ?? "{}") as Manifest;
}

/** A PNG's width, height and colour type, from its header. */
function png(src: string) {
  const inline = icons[publicPath(src)];
  expect(inline, src).toBeDefined();
  const bytes = Uint8Array.from(atob((inline ?? "").replace(/^data:[^,]*,/, "")), (c) => c.charCodeAt(0));
  const view = new DataView(bytes.buffer);
  expect(String.fromCharCode(bytes[1] ?? 0, bytes[2] ?? 0, bytes[3] ?? 0)).toBe("PNG");
  return { width: view.getUint32(16), height: view.getUint32(20), colourType: bytes[25] };
}

describe("the page as a home-screen app", () => {
  it("is the till's, or the kitchen display's, in the surface's canvas", () => {
    expect(homeScreenOf("till", "paper")).toEqual({
      manifest: "/till.webmanifest",
      title: "mez Till",
      themeColor: "#F8F3E9",
      statusBar: "default",
    });
    expect(homeScreenOf("kitchen", "ink")).toEqual({
      manifest: "/kitchen.webmanifest",
      title: "mez Kitchen",
      themeColor: "#241C17",
      statusBar: "black",
    });
    expect(homeScreenOf("kitchen", "paper").themeColor).toBe(canvas.paper);
  });

  it("takes its colours from the tokens", () => {
    const tokens = tokensCss.toLowerCase();
    expect(tokens).toContain(`--parchment: ${canvas.paper.toLowerCase()};`);
    expect(tokens).toContain(`--night: ${canvas.ink.toLowerCase()};`);
  });

  it("has in index.html what an iPad and Android's Chrome read, the till's", () => {
    const till = homeScreenOf("till", "paper");
    expect(html).toContain(`<link rel="manifest" href="${till.manifest}" />`);
    expect(html).toContain(`<meta name="theme-color" content="${till.themeColor}" />`);
    expect(html).toContain(`<meta name="apple-mobile-web-app-title" content="${till.title}" />`);
    expect(html).toContain(`<meta name="apple-mobile-web-app-status-bar-style" content="${till.statusBar}" />`);
    expect(html).toContain('<meta name="apple-mobile-web-app-capable" content="yes" />');
    expect(html).toContain('<meta name="mobile-web-app-capable" content="yes" />');
    expect(html).toContain('<link rel="apple-touch-icon" href="/icons/mez-180.png" />');
    // iOS fills a transparent corner with black: the touch icon is opaque and square.
    expect(png("/icons/mez-180.png")).toEqual({ width: 180, height: 180, colourType: 2 });
  });

  for (const app of ["till", "kitchen"] as const) {
    it(`has a manifest for the ${app} that opens it, full screen, in its colours, with icons that are there`, () => {
      const want = homeScreenOf(app, app === "kitchen" ? "ink" : "paper");
      const m = manifest(want.manifest);
      const start = app === "kitchen" ? "/kitchen" : "/";
      expect(m).toMatchObject({ id: start, start_url: start, scope: start, display: "standalone", name: want.title });
      expect(m.theme_color).toBe(want.themeColor);
      expect(m.background_color).toBe(want.themeColor);
      expect(m.icons.map((i) => i.purpose).sort()).toEqual(["any", "any", "maskable"]);
      for (const icon of m.icons) {
        const [w, h] = icon.sizes.split("x").map(Number);
        expect(icon.type).toBe("image/png");
        const drawn = png(icon.src);
        expect([drawn.width, drawn.height], icon.src).toEqual([w, h]);
        // A maskable icon is cut to Android's shape: it must fill the square.
        if (icon.purpose === "maskable") expect(drawn.colourType, icon.src).toBe(2);
      }
    });
  }

  it("writes tags index.html has", () => {
    for (const selector of Object.values(headTags)) {
      const [, tag, attr, value] = /^(\w+)\[([\w-]+)="([^"]+)"\]$/.exec(selector) ?? [];
      expect(tag, selector).toBeDefined();
      expect(html, selector).toMatch(new RegExp(`<${tag}\\s[^>]*${attr}="${value}"`));
    }
  });

  /** A head with index.html's tags, by selector, recording what is written; nothing else answers. */
  function head() {
    const set: Record<string, string> = {};
    const known = new Set<string>(Object.values(headTags));
    const dataset: Record<string, string | undefined> = {};
    const doc: SurfaceDoc = {
      documentElement: { dataset },
      querySelector: (selector) => (known.has(selector) ? { setAttribute: (name, value) => void (set[`${selector} ${name}`] = value) } : null),
    };
    return { doc, set, dataset };
  }

  it("is written onto the page's head", () => {
    const { doc, set } = head();
    applyHomeScreen(doc, homeScreenOf("kitchen", "ink"));
    expect(set).toEqual({
      'link[rel="manifest"] href': "/kitchen.webmanifest",
      'meta[name="theme-color"] content': "#241C17",
      'meta[name="apple-mobile-web-app-title"] content': "mez Kitchen",
      'meta[name="apple-mobile-web-app-status-bar-style"] content': "black",
    });
    // A page without the tags is left as it is.
    expect(() => applyHomeScreen({ querySelector: () => null }, homeScreenOf("till", "paper"))).not.toThrow();
  });

  it("follows the kitchen's surface with the bars' colours, and only those", () => {
    const { doc, set, dataset } = head();
    paintSurface(doc, "paper");
    expect(dataset.surface).toBe("paper");
    expect(set).toEqual({
      'meta[name="theme-color"] content': "#F8F3E9",
      'meta[name="apple-mobile-web-app-status-bar-style"] content': "default",
    });
    paintSurface(doc, "ink");
    expect(dataset.surface).toBe("ink");
    expect(set['meta[name="theme-color"] content']).toBe("#241C17");
  });
});
