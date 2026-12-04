// The wizard's page (D24, retuned in Phase 19 Task 20d): the mark and the
// welcome, the numbered steps, one card for whatever is being asked, and
// where it is served from. It scrolls as a page, where the design is a fixed
// card: a 768px screen has no room for 880px of it (setup-wizard.md). No
// decoration: the pale round, the small-caps line and the script line went
// with the first language (tokens.md, Layout).
//
// On a short screen the head gives way first: a smaller logo, and the lead
// only where a run of steps begins. The step's own row of
// buttons, the last thing in the card, stays at the foot of the window while
// the card runs past it, so Continue is never a scroll away (SET-4). While it
// lies over the card it has an edge, a hairline and the scroll cue's shade,
// so what is under it is known to be there (SET-18), and the page keeps room
// at its foot for the row as tall as it is, so a field or an answer that is
// scrolled to is never under it, on a phone's two rows of buttons too.

import { CheckIcon, MinusIcon } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, type ReactNode, type RefObject } from "react";
import { Logo } from "../../ui";
import { cx } from "../../ui/cx";
import { focusButton } from "../../ui/focus";
import { footAsked } from "./reveal";
import { useStepArrival } from "./use-step-arrival";
import { stroke } from "../../ui/stroke";

export interface FrameStep {
  readonly key: string;
  readonly name: string;
  /** Said under its name before it is reached, so skipping it is no surprise (S1). */
  readonly optional?: boolean;
}

interface SetupFrameProps {
  /**
   * Under the welcome: how long this is, or what is going on instead. With
   * none there is no welcome: a notice that the venue cannot be set up here,
   * or is set up already, is not welcomed to setting it up (SET-25), and
   * its own title is the page's heading.
   */
  lead?: string;
  /** Whether the lead still shows on a short screen. It says what a run of steps is; once into it, the room is the card's. */
  leadWhenShort?: boolean;
  /** The steps and which is in hand; omitted where there are no questions to show. */
  steps?: readonly FrameStep[];
  current?: number;
  /** Steps passed over without doing them, by key: marked skipped, never done (SET-2). */
  skipped?: ReadonlySet<string>;
  /** Go back to a step already done. Omitted while nothing may be changed. */
  onStep?: ((index: number) => void) | undefined;
  /** The card fills the page, as a step's does; a notice's is its own height (SET-13). */
  fill?: boolean;
  /**
   * What makes this an arrival, where it is not the steps and the one in hand:
   * Create's notices, beginning and where it stops, are arrivals of their own
   * on You's step, and take the focus as a step does (SET-40). A frame given
   * one arrives as it is first drawn too: Already set up, drawn afresh where
   * the wizard was (SET-43).
   */
  arrival?: string;
  children: ReactNode;
}

// Every step ends in its row of buttons (Continue, Skip for now, Start
// selling), the last child of its form. That row sticks to the foot of the
// page while the card runs past it, on the card's own ground and over its
// padding, so at rest it looks as it always has. Stuck over the card it has
// an edge (useFoot marks it): a hairline at its head, and above it the shade
// the scroll cue hangs at an edge with more beyond (tokens.md, --shadow-edge).
// Its hairline is there at rest too, the ground's colour, so nothing moves.
const stickyFoot = cx(
  "[&>*>:last-child]:sticky [&>*>:last-child]:bottom-0 [&>*>:last-child]:bg-raised",
  "[&>*>:last-child]:-mx-6 [&>*>:last-child]:-mb-6 [&>*>:last-child]:px-6 [&>*>:last-child]:pb-6 [&>*>:last-child]:rounded-b-card",
  "[&>*>:last-child]:border-t [&>*>:last-child]:border-raised",
  "[&>*>:last-child[data-stuck]]:rounded-b-none [&>*>:last-child[data-stuck]]:border-line",
  "[&>*>:last-child[data-stuck]]:shadow-[0_-16px_16px_-16px_var(--shadow-edge)]",
);

export function SetupFrame({ lead, leadWhenShort = true, steps, current = 0, skipped = noneSkipped, onStep, fill = true, arrival, children }: SetupFrameProps) {
  const page = useRef<HTMLElement>(null);
  const card = useRef<HTMLElement>(null);
  // A frame given an arrival of its own arrives as it is first drawn too (SET-43).
  useStepArrival(arrival ?? (steps ? `${steps.map((s) => s.key).join(" ")}#${current}` : null), page, card, arrival !== undefined);
  useFoot(page, card);

  return (
    // The room kept at the foot is the row's own height, and a little over (--foot, useFoot); at the
    // top a little, for the field read-on brings there (SET-28).
    <main ref={page} className="relative h-screen overflow-y-auto overflow-x-hidden scroll-pt-4 scroll-pb-[calc(var(--foot,7rem)_+_1rem)] bg-canvas text-fg">
      <div className="relative mx-auto flex min-h-screen w-full max-w-232 flex-col gap-6 p-6 short:gap-4 short:p-4 md:p-8">
        {/* On a phone on its side, 480px tall or less, the head is read, not drawn: the logo and the welcome
            took 210 of 390px (SET-34). The steps' rounds lead. */}
        <header className="[@media(max-height:30rem)]:sr-only">
          <Logo className="h-9 short:h-7" />
          {lead !== undefined && (
            <>
              <h1 className="mt-5 text-title leading-tight font-title short:mt-3">Welcome. Let&rsquo;s set up your venue.</h1>
              <p className={cx("mt-1 max-w-xl text-base text-fg-2", !leadWhenShort && "short:hidden")}>{lead}</p>
            </>
          )}
        </header>

        {steps && <Steps steps={steps} current={current} skipped={skipped} onStep={onStep} />}

        <section
          ref={card}
          className={cx(
            "flex flex-col rounded-card border border-line bg-raised p-6 shadow-card [&_h1]:outline-none [&_h2]:outline-none",
            fill && "flex-1",
            stickyFoot,
          )}
        >
          {children}
        </section>

        <footer className="mt-auto flex flex-wrap items-center gap-4">
          <p className="ml-auto text-sm text-fg-3">{window.location.host}</p>
        </footer>
      </div>
    </main>
  );
}

const noneSkipped: ReadonlySet<string> = new Set();

/**
 * Keeps the page's room at its foot as tall as the step's row of buttons
 * (--foot on the page), and marks the row while it lies over the card
 * (data-stuck): it does while the card's end, where the row rests, is below
 * the window's. Measured as the page scrolls or changes size, and as each
 * draw is laid out, before any step's effect scrolls an answer into view: a
 * step's row can grow with the answer (three buttons on a phone's two lines).
 */
function useFoot(page: RefObject<HTMLElement>, card: RefObject<HTMLElement>): void {
  const measure = useRef(() => {});
  useLayoutEffect(() => {
    measure.current = () => {
      const main = page.current;
      const here = card.current;
      const row = here?.firstElementChild?.lastElementChild;
      if (!main || !here || !(row instanceof HTMLElement)) return;
      main.style.setProperty("--foot", `${row.offsetHeight}px`);
      // The row rests inside the card's padding, on its border: 2px for that border and rounding.
      row.toggleAttribute("data-stuck", here.getBoundingClientRect().bottom > main.getBoundingClientRect().bottom + 2);
    };
    measure.current();
  });
  useEffect(() => {
    const main = page.current;
    const here = card.current;
    if (!main || !here) return;
    const run = () => measure.current();
    main.addEventListener("scroll", run, { passive: true });
    // Asked before an answer or a field is scrolled into view (reveal.ts): measured then and there.
    main.addEventListener(footAsked, run);
    const sizes = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(run);
    sizes?.observe(main);
    sizes?.observe(here);
    return () => {
      main.removeEventListener("scroll", run);
      main.removeEventListener(footAsked, run);
      sizes?.disconnect();
    };
  }, [page, card]);
}

interface StepsProps {
  steps: readonly FrameStep[];
  current: number;
  skipped: ReadonlySet<string>;
  onStep?: ((index: number) => void) | undefined;
}

function Steps({ steps, current, skipped, onStep }: StepsProps) {
  return (
    <ol aria-label="Steps" className="flex">
      {steps.map((step, i) => {
        // A skipped step is behind, but not done: a dashed round with a dash, and the word (SET-2).
        const skip = i < current && skipped.has(step.key);
        const done = i < current && !skip;
        const here = i === current;
        const last = i === steps.length - 1;
        // Done is green with a tick (S1 to S3; tokens.md: green is done and good to go), the
        // step in hand is ink, the rest an outline: each also says so in words, below.
        const round = cx(
          // 44px, a finger's: a done one is a way back to its step (SET-22).
          "flex size-11 shrink-0 items-center justify-center rounded-round text-base font-semibold",
          skip
            ? "border-2 border-dashed border-line-strong bg-raised text-fg-3"
            : done
              ? "bg-success text-success-fg"
              : here
                ? "bg-accent text-accent-fg"
                : "border-2 border-line-strong bg-raised text-fg-3",
        );
        return (
          <li key={step.key} aria-current={here ? "step" : undefined} className={cx("flex flex-col gap-2", !last && "flex-1")}>
            <div className="flex items-center">
              {done && onStep ? (
                <button type="button" onClick={() => onStep(i)} aria-label={`Back to step ${i + 1}, ${step.name}`} className={cx(round, focusButton)}>
                  <CheckIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
                </button>
              ) : (
                <span className={round}>
                  {skip ? (
                    <MinusIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
                  ) : done ? (
                    <CheckIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
                  ) : (
                    i + 1
                  )}
                </span>
              )}
              {!last && <span aria-hidden="true" className={cx("h-0.5 flex-1", done ? "bg-success" : "bg-line-strong")} />}
            </div>
            {/* Seven names do not fit under seven rounds on a phone's width: there only the step in hand is
                named, and the rest are read and not drawn; the rounds' ticks and dashes still say which are
                done and which skipped (ADR-559). */}
            <span className={cx("pr-3 text-sm font-semibold", here ? "text-fg" : "text-fg-2 max-sm:sr-only")}>
              <span className="sr-only">{skip ? "Skipped: " : done ? "Done: " : here ? "Now: " : ""}</span>
              {step.name}
              {/* Said in a word where everyone reads it, as a skipped step is, not to a screen reader alone (SET-24). */}
              {(skip || done) && (
                <span aria-hidden="true" className="block font-normal text-fg-3">
                  {skip ? "Skipped" : "Done"}
                </span>
              )}
              {/* Said before it is reached, so passing it over is no surprise (S1). */}
              {step.optional && i > current && <span className="block font-normal text-fg-3">Optional</span>}
            </span>
          </li>
        );
      })}
    </ol>
  );
}
