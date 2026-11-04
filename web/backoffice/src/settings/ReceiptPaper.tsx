// A sample receipt as the printer would put it on paper, drawn from the lines
// the server laid out with the code that prints a real one (backoffice-settings.md,
// "Receipt"). Columns are characters: the paper is as wide as the printer's line.

import type { CSSProperties } from "react";
import type { ReceiptPreviewLine, ReceiptPreviewResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { LogoInk } from "./LogoInk";
import { qrWidth } from "./receipt-logic";

// Geist Mono (font-receipt, tokens.md): a receipt's columns only line up in a
// face where every character is as wide as the next, as on the printer.
const PAPER_FONT: CSSProperties = { fontSize: "13px", lineHeight: 1.45 };

export function ReceiptPaper({ preview }: { preview: ReceiptPreviewResponse }) {
  return (
    <div className="relative overflow-x-auto">
      <div
        role="img"
        aria-label={`A sample receipt, ${preview.columns} characters wide`}
        className="mx-auto rounded border border-line bg-raised px-4 py-5 font-receipt shadow-rest"
        style={{ ...PAPER_FONT, width: `calc(${preview.columns}ch + 2rem + 2px)` }}
      >
        {preview.lines.map((l, i) => (
          <PaperLine key={i} line={l} dots={preview.dots} />
        ))}
      </div>
    </div>
  );
}

function PaperLine({ line: l, dots }: { line: ReceiptPreviewLine; dots: number }) {
  if (l.image && l.image_dots && l.image_rows) {
    // The logo's raster (ADR-468), as wide on the strip as it is on the
    // line: the server pads it to the paper's dots with the picture in the
    // middle, as the printer gets it.
    return (
      <div className="py-1">
        <LogoInk image={l.image} dots={l.image_dots} rows={l.image_rows} width={qrWidth(l.image_dots, dots)} label="The venue's logo" />
      </div>
    );
  }
  if (l.qr) {
    // A QR as a square where the printer puts it, as wide as it prints on
    // the line: the pattern says what it is; its data is a link, not text.
    return (
      <div className="flex justify-center py-1" role="img" aria-label="A QR code: the bill's UPI payment">
        <div className="aspect-square border-4 border-fg" style={{ ...QR_SQUARE, width: qrWidth(l.qr_dots, dots) }} />
      </div>
    );
  }
  if (l.barcode) {
    return (
      <div className="flex flex-col items-center py-1" aria-hidden="true">
        <div
          className="h-9 w-3/4"
          style={{ background: "repeating-linear-gradient(90deg, var(--fg) 0 2px, transparent 2px 5px, var(--fg) 5px 6px, transparent 6px 9px)" }}
        />
        <div className="text-center" style={{ fontSize: "11px" }}>
          {l.text}
        </div>
      </div>
    );
  }
  return (
    <div
      className={cx("whitespace-pre", l.bold && "font-bold", l.height > 1 && "py-1")}
      style={{ textAlign: l.align as CSSProperties["textAlign"], minHeight: "1.45em", ...(l.font_b ? FONT_B : {}) }}
    >
      {l.text}
    </div>
  );
}

const QR_SQUARE: CSSProperties = {
  background: "repeating-conic-gradient(var(--fg) 0 25%, transparent 0 50%) 0 0 / 12px 12px",
};

// Font B is 9 dots wide to Font A's 12: at three quarters of the size, its
// line of characters is as wide on screen as it is on paper.
const FONT_B: CSSProperties = { fontSize: "0.75em" };
