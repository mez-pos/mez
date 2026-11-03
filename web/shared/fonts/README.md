# Fonts

Self-hosted, subset, `font-display: swap` (ADR-425, `docs/design/tokens.md`).
All are SIL OFL 1.1; the licences sit next to the files.

| File | Source (github.com/google/fonts, `main`) | Cut | Size |
|---|---|---|---|
| `geist.woff2` | `ofl/geist/Geist[wght].ttf` | `wght` 400 to 700, Latin, `tnum` and `case` kept | 18 KB |
| `geist-mono.woff2` | `ofl/geistmono/GeistMono[wght].ttf` | `wght` 400 to 700, Latin | 14 KB |
| `noto-sans-devanagari.woff2` | `ofl/notosansdevanagari/NotoSansDevanagari[wdth,wght].ttf` | `wdth` 100, `wght` 400 to 700, the script's block, every layout feature | 73 KB |
| `noto-sans-kannada.woff2` | `ofl/notosanskannada/NotoSansKannada[wdth,wght].ttf` | the same | 48 KB |
| `noto-sans-tamil.woff2` | `ofl/notosanstamil/NotoSansTamil[wdth,wght].ttf` | the same | 26 KB |
| `noto-sans-telugu.woff2` | `ofl/notosanstelugu/NotoSansTelugu[wdth,wght].ttf` | the same | 63 KB |
| `noto-sans-malayalam.woff2` | `ofl/notosansmalayalam/NotoSansMalayalam[wdth,wght].ttf` | the same | 42 KB |

`fonts.css` declares all seven, for the venue's screens. Geist sets
everything; Geist Mono sets the receipt and KOT previews and nothing else
(`font-receipt`); each Noto face declares its script's block as its
`unicode-range`, so a browser fetches it only when that script is on the
page. `guest.css` declares Geist alone, inside the guest's 72 KB font
budget (`scripts/check-size.mjs`, ADR-397); the font stack still names the
Noto faces, so a phone that has them installed sets a venue's language in
them.

Geist has tabular figures (`tnum`), and every app's root turns them on
(`tokens.css`), so a column of rupees aligns with no class. That is why
Archivo, the numeral face of the first two languages, is gone (ADR-128,
ADR-425). Geist has the rupee; it has no thin space (U+2009), which falls
back to the system face at no visible cost.

Fraunces, DM Sans, Archivo and Caveat left the apps in Phase 19 Task 2a.
The logo's wordmark is drawn from Fraunces as outlines in `../brand/`,
whose licence is kept there as `OFL-fraunces.txt`.

## Rebuild

Needs Python with `fonttools` and `brotli` (`pip install fonttools brotli`).
Download the upstream files above into one empty directory, then:

```sh
python -I build-fonts.py <that directory>
```

`build-fonts.py` instances each face to weights 400 to 700 (and `wdth` 100
for Noto), subsets it, and writes the `.woff2` files here, printing their
sizes. Geist keeps `tnum` explicitly: pyftsubset drops it by default, and
every number in the product depends on it. The Noto faces keep every layout
feature, because Indic shaping needs them.
