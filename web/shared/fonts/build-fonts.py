"""Cut mez's self-hosted faces from the upstream variable fonts (fonts/README.md).

Usage: python -I build-fonts.py <directory with the upstream .ttf files>

Writes the .woff2 files next to this script. Needs fonttools and brotli
(`pip install fonttools brotli`). Each face is instanced to the weights the
apps use (400 to 700) and subset to the characters they set: Latin for Geist
and Geist Mono, one script each for the Noto faces, whose every layout
feature is kept because Indic shaping needs them.
"""

import sys
from io import BytesIO
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

HERE = Path(__file__).resolve().parent

# Latin, Latin-1, typographic punctuation, the euro and the rupee: what the
# apps set in Latin, as the faces before these were cut.
LATIN = (
    "U+0020-007E,U+00A0-00FF,U+0131,U+0152-0153,U+02C6,U+02DA,U+02DC,U+2009,"
    "U+2013-2014,U+2018-201A,U+201C-201E,U+2022,U+2026,U+2030,U+2039-203A,"
    "U+20AC,U+20B9,U+2122,U+2190-2193,U+2212,U+2215,U+FEFF,U+FFFD"
)

# What every Indic face also carries: space, the dandas, ZWNJ and ZWJ, the
# dotted circle shaping draws for a stray mark, and the rupee.
INDIC_COMMON = "U+0020,U+00A0,U+0964-0965,U+200C-200D,U+25CC,U+20B9"

# (output, upstream file, axes to pin, unicodes, layout features)
FACES = [
    ("geist.woff2", "Geist[wght].ttf", {"wght": (400, 700)}, LATIN, ["tnum", "case", "kern", "liga", "calt", "ccmp", "locl", "mark", "mkmk"]),
    ("geist-mono.woff2", "GeistMono[wght].ttf", {"wght": (400, 700)}, LATIN, ["case", "ccmp", "locl", "mark", "mkmk"]),
    ("noto-sans-devanagari.woff2", "NotoSansDevanagari[wdth,wght].ttf", {"wdth": 100, "wght": (400, 700)}, "U+0900-097F,U+A8E0-A8FF," + INDIC_COMMON, ["*"]),
    ("noto-sans-kannada.woff2", "NotoSansKannada[wdth,wght].ttf", {"wdth": 100, "wght": (400, 700)}, "U+0C80-0CFF," + INDIC_COMMON, ["*"]),
    ("noto-sans-tamil.woff2", "NotoSansTamil[wdth,wght].ttf", {"wdth": 100, "wght": (400, 700)}, "U+0B80-0BFF," + INDIC_COMMON, ["*"]),
    ("noto-sans-telugu.woff2", "NotoSansTelugu[wdth,wght].ttf", {"wdth": 100, "wght": (400, 700)}, "U+0C00-0C7F," + INDIC_COMMON, ["*"]),
    ("noto-sans-malayalam.woff2", "NotoSansMalayalam[wdth,wght].ttf", {"wdth": 100, "wght": (400, 700)}, "U+0D00-0D7F," + INDIC_COMMON, ["*"]),
]


def unicodes(ranges: str) -> list[int]:
    out: list[int] = []
    for part in ranges.split(","):
        lo, _, hi = part.removeprefix("U+").partition("-")
        out.extend(range(int(lo, 16), int(hi or lo, 16) + 1))
    return out


def cut(source: Path, output: Path, axes: dict, chars: str, features: list[str]) -> int:
    instanced = instancer.instantiateVariableFont(TTFont(source), axes)
    # Written out and read back: Geist Mono's gvar has no entry for some
    # composite glyphs until it is compiled, and the subsetter wants one.
    buffer = BytesIO()
    instanced.save(buffer)
    buffer.seek(0)
    font = TTFont(buffer)
    options = subset.Options()
    options.flavor = "woff2"
    options.hinting = False
    options.desubroutinize = True
    options.layout_features = features
    options.name_IDs = ["*"]
    subsetter = subset.Subsetter(options)
    subsetter.populate(unicodes=unicodes(chars))
    subsetter.subset(font)
    font.flavor = "woff2"
    font.save(output)
    return output.stat().st_size


def main() -> None:
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    upstream = Path(sys.argv[1])
    for output, source, axes, chars, features in FACES:
        size = cut(upstream / source, HERE / output, axes, chars, features)
        print(f"{output:30} {size / 1024:6.1f} KB")


if __name__ == "__main__":
    main()
