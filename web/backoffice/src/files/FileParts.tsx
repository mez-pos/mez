// What every dialog that takes a file shares (backoffice-menu.md, "Import"
// and "Change prices"; backoffice-stock.md, "Import"): the button that opens
// the file picker, a numbered step, the note asked to be read first, what a
// checked file would do, and the table of what is wrong with a file. The five
// dialogs, three on Menu and two on Inventory, look alike because they draw
// these (Phase 19 Task 18a1).

import { useId, type ReactNode } from "react";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { whereOf, type FileProblem } from "./file-logic";

/**
 * A label that opens a file picker, drawn as a secondary button. Its input is
 * hidden inside it, so the ring shows while the input holds the focus.
 */
export const chooseClass = cx(buttonClass("secondary", "tap"), "cursor-pointer focus-within:outline-2");

interface ChooseFileProps {
  label: string;
  onChoose: (file: File | undefined) => void;
}

/** A button that opens the file picker. The same file may be chosen twice: it may have been edited since. */
export function ChooseFile({ label, onChoose }: ChooseFileProps) {
  const id = useId();
  return (
    <label htmlFor={id} className={chooseClass}>
      {label}
      <input
        id={id}
        type="file"
        accept=".csv,text/csv"
        className="sr-only"
        onChange={(e) => {
          onChoose(e.target.files?.[0]);
          e.target.value = "";
        }}
      />
    </label>
  );
}

/** One numbered step of getting a file ready: the figure in the margin, with no circle round it. */
export function Step({ n, children }: { n: number; children: ReactNode }) {
  return (
    <li className="flex items-start gap-3">
      <span aria-hidden="true" className="w-6 shrink-0 pt-1 text-right text-base font-semibold tabular-nums text-fg-muted">
        {n}.
      </span>
      <div className="flex min-w-0 flex-col items-start gap-2 pt-1">{children}</div>
    </li>
  );
}

/**
 * What the dialog asks to be read first, on the mustard tint, which asks
 * (tokens.md): the menu changed since the file was checked, or a price
 * would be nothing.
 */
export function FileNote({ children, strong = false }: { children: ReactNode; strong?: boolean }) {
  return <p className={cx("rounded bg-highlight-tint p-3 text-fg", strong && "font-semibold")}>{children}</p>;
}

/** What a checked file would do: its first line the headline, at 20px, the rest under it. */
export function FileSummary({ lines }: { lines: readonly string[] }) {
  return (
    <ul className="flex flex-col gap-1">
      {lines.map((line, i) => (
        <li key={line} className={i === 0 ? "font-title text-xl text-fg" : undefined}>
          {line}
        </li>
      ))}
    </ul>
  );
}

interface ProblemsProps {
  /** How many, in which file, and that nothing was done. */
  line: string;
  problems: readonly FileProblem[];
  onChoose: (file: File | undefined) => void;
}

/** What is wrong with a file, by row and column in the server's words, and the way to try again. */
export function Problems({ line, problems, onChoose }: ProblemsProps) {
  return (
    <>
      <p className="font-semibold text-danger">{line}</p>
      <ScrollBox label="Problems in the file" boxClassName="max-h-72 overflow-y-auto rounded border border-line">
        <table aria-label="Problems in the file" className={tableClass}>
          {/* Over the held column's cells, which scroll up under it. */}
          <thead className="sticky top-0 z-3 bg-raised">
            <tr className="border-b border-line">
              <th scope="col" className={headCellClass()}>
                Where
              </th>
              <th scope="col" className={headCellClass()}>
                Column
              </th>
              <th scope="col" className={headCellClass()}>
                What is wrong
              </th>
            </tr>
          </thead>
          <tbody>
            {problems.map((p, i) => (
              <tr key={i} className={rowClass}>
                <td className={cx(cellClass, "whitespace-nowrap tabular-nums")}>{whereOf(p)}</td>
                <td className={cx(cellClass, "whitespace-nowrap font-semibold")}>{p.column}</td>
                <td className={cellClass}>{p.message}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollBox>
      <p>Fix them in the file and choose it again.</p>
      <div>
        <ChooseFile label="Choose the file again" onChoose={onChoose} />
      </div>
    </>
  );
}
