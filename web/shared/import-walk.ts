// Which source file imports which, read from the text (ADR-408, ADR-486).
// The terminal and the back office are fetched in parts, and the parts hold
// only while no file imports, by a plain import, what is meant to be
// fetched apart: nothing in the build says so when one does, the bundler
// quietly puts the screen back into the file every visit parses. Each
// app's bundle-split test walks its own sources with this. For tests only:
// no app imports it. It is among the sources it walks, so its comments never
// write a relative path in quotes after the word that ends an import.

/** A path joined and tidied, "a/b" with "../c" being "a/c". Written here: the app's own types have no Node. */
export function join(dir: string, specifier: string): string {
  const parts: string[] = [];
  for (const part of [...dir.split("/"), ...specifier.split("/")]) {
    if (part === "" || part === ".") continue;
    if (part === ".." && parts.length > 0 && parts[parts.length - 1] !== "..") parts.pop();
    else parts.push(part);
  }
  return parts.join("/");
}

/** The folder a file is in. */
const folderOf = (file: string): string => file.slice(0, Math.max(0, file.lastIndexOf("/")));

/** An import or export statement that names a file of ours: `import x from`, `export x from`, or a bare import. */
const STATEMENT = /^(?:import|export)\s+(type\s+)?([\w\s{},*$]*?)\s*from\s+"(\.[^"]+)"|^import\s+"(\.[^"]+)"/gm;
/** Every file of ours a source names, however it is written: what STATEMENT must account for. */
const ANY_NAMED = /\bfrom\s+["'](\.[^"']+)["']|^\s*import\s+["'](\.[^"']+)["']/gm;
/** A file fetched apart: an `import(...)` of ours. */
const FETCHED = /import\("(\.[^"]+)"\)/g;

export interface ImportWalk {
  /** The files a file imports when it runs. Not one fetched apart, nor a type, which is gone once compiled. */
  staticImports(file: string): string[];
  /** The files a file's own imports, and theirs, bring in with it. */
  graph(entry: string): Set<string>;
  /** What a file fetches apart: its `import(...)`s. */
  fetchedApart(file: string): string[];
  /** Statements the walk cannot read (a comment inside braces, single quotes), by file: the checks would pass without them. */
  unread(): string[];
  /** Imports that name no file the walk has. */
  unnamed(): string[];
}

/** A walk over sources by their path from the app's own folder, as `import.meta.glob` gives them with `?raw`. */
export function importWalk(files: Record<string, string>): ImportWalk {
  const sources = new Map(Object.entries(files).map(([file, text]) => [join("", file), text]));

  const resolve = (from: string, specifier: string): string | null => {
    const base = join(folderOf(from), specifier);
    return [base, `${base}.ts`, `${base}.tsx`, `${base}/index.ts`, `${base}/index.tsx`].find((f) => sources.has(f)) ?? null;
  };

  const staticImports = (file: string): string[] => {
    const text = sources.get(file) ?? "";
    return [...text.matchAll(STATEMENT)].flatMap(([, typeOnly, names = "", from, bare]) => {
      const specifier = from ?? bare;
      if (!specifier || typeOnly) return [];
      // An import of types alone, each named `type A`, is a type too.
      const braces = names.match(/^\{([^}]*)\}$/);
      const allTypes = braces?.[1]?.split(",").every((name) => name.trim() === "" || name.trim().startsWith("type "));
      if (allTypes) return [];
      const target = resolve(file, specifier);
      return target ? [target] : [];
    });
  };

  const graph = (entry: string): Set<string> => {
    const seen = new Set([entry]);
    const queue = [entry];
    for (let file = queue.shift(); file; file = queue.shift()) {
      for (const next of staticImports(file)) {
        if (!seen.has(next)) {
          seen.add(next);
          queue.push(next);
        }
      }
    }
    return seen;
  };

  const fetchedApart = (file: string): string[] =>
    [...(sources.get(file) ?? "").matchAll(FETCHED)].flatMap(([, specifier]) => {
      const target = specifier ? resolve(file, specifier) : null;
      return target ? [target] : [];
    });

  const unread = (): string[] =>
    [...sources].flatMap(([file, text]) => {
      const missed = [...text.matchAll(ANY_NAMED)].length - [...text.matchAll(STATEMENT)].length;
      return missed === 0 ? [] : [`${file}: ${missed} not read`];
    });

  const unnamed = (): string[] =>
    [...sources].flatMap(([file, text]) =>
      [...text.matchAll(ANY_NAMED)]
        .map(([, from, bare]) => from ?? bare ?? "")
        .filter((specifier) => !specifier.endsWith(".css") && resolve(file, specifier) === null)
        .map((specifier) => `${file}: ${specifier}`),
    );

  return { staticImports, graph, fetchedApart, unread, unnamed };
}
